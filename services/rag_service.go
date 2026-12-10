package services

import (
    "bytes"
    "context-aware-ai/models"
    "encoding/gob"
    "sort"

    "gorm.io/gorm"
)

type RAGService struct {
    DB            *gorm.DB
    OllamaService *OllamaService
}

func encodeEmbedding(vec []float64) []byte {
    var buf bytes.Buffer
    _ = gob.NewEncoder(&buf).Encode(vec)
    return buf.Bytes()
}

func decodeEmbedding(b []byte) []float64 {
    var vec []float64
    _ = gob.NewDecoder(bytes.NewReader(b)).Decode(&vec)
    return vec
}

func (r *RAGService) DeleteDocumentsByTabID(userID uint, tabID string) error {
    return r.DB.Where("user_id = ? AND tab_id = ?", userID, tabID).Delete(&models.Document{}).Error
}


func (r *RAGService) IndexChunk(userID uint, tabID string, source, content string) error {
    emb, err := r.OllamaService.GetEmbedding(content)
    if err != nil {
        return err
    }

    emb = normalize(emb)

    doc := models.Document{
        UserID:    userID,
        TabID:     tabID,
        Source:    source,
        Content:   content,
        Embedding: encodeEmbedding(emb),
    }

    return r.DB.Create(&doc).Error
}

func (r *RAGService) Search(userID uint, tabID string, query string, topK int) ([]models.Document, error) {
    qEmb, err := r.OllamaService.GetEmbedding(query)
    if err != nil {
        return nil, err
    }
	
    qEmb = normalize(qEmb)
    var docs []models.Document
    if err := r.DB.Where("user_id = ? AND tab_id = ?", userID, tabID).Find(&docs).Error; err != nil {
        return nil, err
    }

    type scored struct {
        Doc   models.Document
        Score float64
    }

    results := make([]scored, 0, len(docs))
    for _, d := range docs {
        emb := decodeEmbedding(d.Embedding)
        score := dotProduct(qEmb, emb)
        results = append(results, scored{Doc: d, Score: score})
    }

    sort.Slice(results, func(i, j int) bool {
        return results[i].Score > results[j].Score
    })

    if len(results) > topK {
        results = results[:topK]
    }

    final := make([]models.Document, len(results))
    for i, r := range results {
        final[i] = r.Doc
    }
    return final, nil
}
