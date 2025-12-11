package gemini

import (
	"context"
	"go_blog/config"

	"github.com/rs/zerolog/log"
	"google.golang.org/genai"
)

type GeminiAIInterface interface {
	GetGeneratedContentNews(ctx context.Context, title string) string
}

type GeminiAI struct {
	Config *config.Config
}

func NewGeminiAI(config *config.Config) GeminiAIInterface {
	return &GeminiAI{
		Config: config,
	}
}

// GetGeneratedContentNews implements GeminiAIInterface.
func (g *GeminiAI) GetGeneratedContentNews(ctx context.Context, title string) string {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: g.Config.GeminiAI.GeminiAPIKey,
	})

	if err != nil {
		log.Err(err).Msg("[GEMINI AI] GetGeneratedContentNews - 1 ")
		return ""
	}

	result, _ := client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		genai.Text("Buatkan konten berita berupa text dari judul ini '"+title+"'. Tolong langsung jelaskan isinya tanpa ada salam pembuka."),
		nil,
	)

	return result.Text()
}
