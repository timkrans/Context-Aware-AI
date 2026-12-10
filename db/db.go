package db

import (
	"database/sql"
	"log"

	"context-aware-ai/models"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// remove log will add it back when switch to vectorized db
func Init() {
	var err error
	DB, err = gorm.Open(sqlite.Open("memory.db"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	if err := migrateTabIDsToUUID(DB); err != nil {
		log.Fatal("Failed to migrate tab IDs:", err)
	}

	DB.AutoMigrate(
		&models.User{},
		&models.Tab{},
		&models.Memory{},
		&models.Document{},
	)
}

func migrateTabIDsToUUID(db *gorm.DB) error {
	if !db.Migrator().HasTable("tabs") {
		return nil
	}

	var idType string
	if err := db.Raw("SELECT type FROM pragma_table_info('tabs') WHERE name = 'id'").Scan(&idType).Error; err != nil {
		return err
	}
	if idType == "" || idType == "TEXT" {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for _, stmt := range []string{
			`CREATE TABLE tabs_new (
				id TEXT PRIMARY KEY,
				user_id INTEGER,
				name TEXT
			)`,
			`CREATE TABLE memories_new (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				text TEXT,
				embedding BLOB,
				user_id INTEGER,
				tab_id TEXT,
				created_at DATETIME
			)`,
			`CREATE TABLE documents_new (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER,
				tab_id TEXT,
				source TEXT,
				content TEXT,
				embedding BLOB
			)`,
		} {
			if err := tx.Exec(stmt).Error; err != nil {
				return err
			}
		}

		tabRows, err := tx.Raw("SELECT id, user_id, name FROM tabs").Rows()
		if err != nil {
			return err
		}
		idMap := make(map[int64]string)
		for tabRows.Next() {
			var oldID int64
			var userID int64
			var name string
			if err := tabRows.Scan(&oldID, &userID, &name); err != nil {
				tabRows.Close()
				return err
			}
			newID := uuid.NewString()
			idMap[oldID] = newID
			if err := tx.Exec(
				"INSERT INTO tabs_new (id, user_id, name) VALUES (?, ?, ?)",
				newID, userID, name,
			).Error; err != nil {
				tabRows.Close()
				return err
			}
		}
		if err := tabRows.Err(); err != nil {
			tabRows.Close()
			return err
		}
		tabRows.Close()

		if tx.Migrator().HasTable("memories") {
			memRows, err := tx.Raw("SELECT id, text, embedding, user_id, tab_id, created_at FROM memories").Rows()
			if err != nil {
				return err
			}
			for memRows.Next() {
				var (
					id        int64
					text      string
					embedding []byte
					userID    int64
					tabID     int64
					createdAt sql.NullString
				)
				if err := memRows.Scan(&id, &text, &embedding, &userID, &tabID, &createdAt); err != nil {
					memRows.Close()
					return err
				}
				newTabID, ok := idMap[tabID]
				if !ok {
					log.Printf("skipping orphaned memory %d (missing tab %d)", id, tabID)
					continue
				}
				if err := tx.Exec(
					"INSERT INTO memories_new (id, text, embedding, user_id, tab_id, created_at) VALUES (?, ?, ?, ?, ?, ?)",
					id, text, embedding, userID, newTabID, createdAt,
				).Error; err != nil {
					memRows.Close()
					return err
				}
			}
			if err := memRows.Err(); err != nil {
				memRows.Close()
				return err
			}
			memRows.Close()
		}

		if tx.Migrator().HasTable("documents") {
			docRows, err := tx.Raw("SELECT id, user_id, tab_id, source, content, embedding FROM documents").Rows()
			if err != nil {
				return err
			}
			for docRows.Next() {
				var (
					id        int64
					userID    int64
					tabID     int64
					source    string
					content   string
					embedding []byte
				)
				if err := docRows.Scan(&id, &userID, &tabID, &source, &content, &embedding); err != nil {
					docRows.Close()
					return err
				}
				newTabID, ok := idMap[tabID]
				if !ok {
					log.Printf("skipping orphaned document %d (missing tab %d)", id, tabID)
					continue
				}
				if err := tx.Exec(
					"INSERT INTO documents_new (id, user_id, tab_id, source, content, embedding) VALUES (?, ?, ?, ?, ?, ?)",
					id, userID, newTabID, source, content, embedding,
				).Error; err != nil {
					docRows.Close()
					return err
				}
			}
			if err := docRows.Err(); err != nil {
				docRows.Close()
				return err
			}
			docRows.Close()
		}

		for _, stmt := range []string{
			"DROP TABLE IF EXISTS memories",
			"DROP TABLE IF EXISTS documents",
			"DROP TABLE IF EXISTS tabs",
			"ALTER TABLE tabs_new RENAME TO tabs",
			"ALTER TABLE memories_new RENAME TO memories",
			"ALTER TABLE documents_new RENAME TO documents",
			"CREATE INDEX IF NOT EXISTS idx_tabs_user_id ON tabs(user_id)",
			"CREATE INDEX IF NOT EXISTS idx_memories_user_id ON memories(user_id)",
			"CREATE INDEX IF NOT EXISTS idx_memories_tab_id ON memories(tab_id)",
		} {
			if err := tx.Exec(stmt).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
