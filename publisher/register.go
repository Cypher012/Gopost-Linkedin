package publisher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func RegisterImageUpload(accessToken, personURN string) (string, string, error) {
	payload := map[string]any{
		"registerUploadRequest": map[string]any{
			"owner":   personURN,
			"recipes": []string{"urn:li:digitalmediaRecipe:feedshare-image"},
			"serviceRelationships": []map[string]any{
				{
					"identifier":       "urn:li:userGeneratedContent",
					"relationshipType": "OWNER",
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.linkedin.com/v2/assets?action=registerUpload", bytes.NewBuffer(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("register image failed: %s: %s", resp.Status, string(body))
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", err
	}

	value, ok := result["value"].(map[string]any)
	if !ok {
		return "", "", fmt.Errorf("unexpected response from linkedin")
	}

	asset, ok := value["asset"].(string)
	if !ok {
		return "", "", fmt.Errorf("linkedin response missing upload asset")
	}
	uploadMechanism, ok := value["uploadMechanism"].(map[string]any)
	if !ok {
		return "", "", fmt.Errorf("linkedin response missing upload mechanism")
	}
	mediaUpload, ok := uploadMechanism["com.linkedin.digitalmedia.uploading.MediaUploadHttpRequest"].(map[string]any)
	if !ok {
		return "", "", fmt.Errorf("linkedin response missing media upload request")
	}
	uploadURL, ok := mediaUpload["uploadUrl"].(string)
	if !ok {
		return "", "", fmt.Errorf("linkedin response missing upload url")
	}

	return asset, uploadURL, nil
}
