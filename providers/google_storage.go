package providers

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

// GoogleStorageProvider implementa StorageProvider usando Google Cloud Storage
type GoogleStorageProvider struct {
	client     *storage.Client
	bucketName string
}

// NewGoogleStorageProvider cria uma nova instância do Google Storage Provider
func NewGoogleStorageProvider(credentialsFile, bucketName string) (*GoogleStorageProvider, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("erro ao inicializar Google Cloud Storage: %v", err)
	}

	return &GoogleStorageProvider{
		client:     client,
		bucketName: bucketName,
	}, nil
}

// UploadAudio faz upload do áudio para o bucket
func (g *GoogleStorageProvider) UploadAudio(audioData []byte, filename string) (string, error) {
	ctx := context.Background()

	// Gerar nome único para o arquivo se não fornecido
	if filename == "" {
		timestamp := time.Now().Unix()
		filename = fmt.Sprintf("audio_%d.mp3", timestamp)
	}

	// Upload para Google Cloud Storage
	bucket := g.client.Bucket(g.bucketName)
	obj := bucket.Object(filename)
	writer := obj.NewWriter(ctx)
	writer.ContentType = "audio/mpeg"

	// Escrever dados do áudio
	if _, err := writer.Write(audioData); err != nil {
		return "", fmt.Errorf("erro ao escrever áudio: %v", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("erro ao fechar writer: %v", err)
	}

	// URL pública do áudio
	audioURL := fmt.Sprintf("https://storage.googleapis.com/%s/%s", g.bucketName, filename)

	log.Printf("📤 Áudio enviado para: %s", audioURL)
	return audioURL, nil
}

// DeleteAudio deleta o áudio do bucket
func (g *GoogleStorageProvider) DeleteAudio(audioURL string) error {
	// Extrair o nome do arquivo da URL
	// Exemplo: https://storage.googleapis.com/keninduty/audio_1751819757.mp3
	// Precisamos extrair: audio_1751819757.mp3

	// Remover o prefixo da URL
	prefix := fmt.Sprintf("https://storage.googleapis.com/%s/", g.bucketName)
	filename := strings.TrimPrefix(audioURL, prefix)

	if filename == audioURL {
		return fmt.Errorf("erro ao extrair nome do arquivo da URL: %s", audioURL)
	}

	ctx := context.Background()
	bucket := g.client.Bucket(g.bucketName)
	obj := bucket.Object(filename)

	// Deletar o objeto
	if err := obj.Delete(ctx); err != nil {
		return fmt.Errorf("erro ao deletar áudio %s: %v", filename, err)
	}

	log.Printf("🗑️ Áudio deletado com sucesso: %s", filename)
	return nil
}
