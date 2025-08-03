package google

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"

	"google.golang.org/api/option"
	texttospeech "google.golang.org/api/texttospeech/v1"
)

// TTSProvider implementa TTSProvider usando Google Cloud Text-to-Speech
type TTSProvider struct {
	service *texttospeech.Service
}

// NewTTSProvider cria uma nova instância do Google TTS Provider
func NewTTSProvider(credentialsFile string) (*TTSProvider, error) {
	ctx := context.Background()
	service, err := texttospeech.NewService(ctx, option.WithCredentialsFile(credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("erro ao inicializar Text-to-Speech: %v", err)
	}

	return &TTSProvider{
		service: service,
	}, nil
}

// GenerateAudio converte texto para áudio usando Google Cloud TTS
func (g *TTSProvider) GenerateAudio(text string) ([]byte, error) {
	ctx := context.Background()

	// Configurar requisição do TTS
	req := &texttospeech.SynthesizeSpeechRequest{
		Input: &texttospeech.SynthesisInput{
			Text: text,
		},
		Voice: &texttospeech.VoiceSelectionParams{
			LanguageCode: "pt-BR",
			Name:         "pt-BR-Neural2-A",
			SsmlGender:   "FEMALE",
		},
		AudioConfig: &texttospeech.AudioConfig{
			AudioEncoding: "MP3",
			SpeakingRate:  1.0,
			Pitch:         0.0,
		},
	}

	// Sintetizar áudio
	resp, err := g.service.Text.Synthesize(req).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("erro na síntese de áudio: %v", err)
	}

	// Decodificar base64 para bytes
	audioBytes, err := base64.StdEncoding.DecodeString(resp.AudioContent)
	if err != nil {
		return nil, fmt.Errorf("erro ao decodificar áudio: %v", err)
	}

	log.Printf("🎵 Áudio gerado com sucesso: %d bytes", len(audioBytes))
	return audioBytes, nil
}
