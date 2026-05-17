package publisher

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
)

func UploadImage(uploadURL, accessToken, imagePath string) error {
	imageBytes, err := os.ReadFile(imagePath)
	if err != nil {
		return fmt.Errorf("reading image: %w", err)
	}

	req, err := http.NewRequest("PUT", uploadURL, bytes.NewBuffer(imageBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "image/png")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed: %s: %s", resp.Status, string(body))
	}

	return nil
}
