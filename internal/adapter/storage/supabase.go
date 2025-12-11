package storage

import (
	"go_blog/config"
	"io"

	"github.com/rs/zerolog/log"
	storage_go "github.com/supabase-community/storage-go"
)

type SupaBaseInterface interface {
	UploadImage(path string, file io.Reader) (string, error)
}

type Supabase struct {
	Config *config.Config
}

func NewSupabase(config *config.Config) SupaBaseInterface {
	return &Supabase{
		Config: config,
	}
}

// UploadImage implements SupaBaseInterface.
func (s *Supabase) UploadImage(path string, file io.Reader) (string, error) {

	client := storage_go.NewClient(s.Config.Supabase.StorageURL, s.Config.Supabase.StorageKey, map[string]string{
		"Content-Type": "image/jpeg",
	})

	_, err := client.UpdateFile(s.Config.Supabase.StorageBucket, path, file)

	if err != nil {
		log.Err(err).Msg("Error Upload Image to Supabase")
		return "", err
	}

	result := client.GetPublicUrl(s.Config.Supabase.StorageBucket, path)

	return result.SignedURL, nil
}
