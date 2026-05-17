package publisher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func Post(accessToken, personURN, content string) error {
	_, err := PostWithImages(accessToken, personURN, content, nil)
	return err
}

func PostWithImages(accessToken, personURN, content string, imagePaths []string) (string, error) {
	var assets []string

	for _, imagePath := range imagePaths {
		asset, uploadURL, err := RegisterImageUpload(accessToken, personURN)
		if err != nil {
			return "", fmt.Errorf("register failed for %s: %w", imagePath, err)
		}

		if err := UploadImage(uploadURL, accessToken, imagePath); err != nil {
			return "", fmt.Errorf("upload failed for %s: %w", imagePath, err)
		}

		assets = append(assets, asset)
	}

	return PostWithAssets(accessToken, personURN, content, assets)
}

func PostWithAssets(accessToken, personURN, content string, assets []string) (string, error) {
	mediaItems := []map[string]any{}
	for _, asset := range assets {
		mediaItems = append(mediaItems, map[string]any{
			"status": "READY",
			"media":  asset,
		})
	}

	shareMediaCategory := "NONE"
	if len(mediaItems) > 0 {
		shareMediaCategory = "IMAGE"
	}

	shareContent := map[string]any{
		"shareCommentary":    map[string]any{"text": content},
		"shareMediaCategory": shareMediaCategory,
	}
	if len(mediaItems) > 0 {
		shareContent["media"] = mediaItems
	}

	payload := map[string]any{
		"author":         personURN,
		"lifecycleState": "PUBLISHED",
		"specificContent": map[string]any{
			"com.linkedin.ugc.ShareContent": shareContent,
		},
		"visibility": map[string]any{
			"com.linkedin.ugc.MemberNetworkVisibility": "PUBLIC",
		},
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.linkedin.com/v2/ugcPosts", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Restli-Protocol-Version", "2.0.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("linkedin API error: %s: %s", resp.Status, string(body))
	}

	return resp.Header.Get("X-RestLi-Id"), nil
}
