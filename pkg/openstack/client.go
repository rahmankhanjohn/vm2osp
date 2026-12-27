package openstack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Client is the OpenStack client for VM migration.
type Client struct {
	endpoint   string
	token      string
	projectID  string
	region     string
	httpClient *http.Client
}

// NewClient creates a new OpenStack client from auth parameters.
func NewClient(authURL, username, password, projectName, region, domainName string) (*Client, error) {
	token, projectID, err := authenticate(authURL, username, password, projectName, domainName)
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate: %w", err)
	}

	return &Client{
		endpoint:   authURL,
		token:      token,
		projectID:  projectID,
		region:     region,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// NewClientFromEnv creates a client from OS_* environment variables.
func NewClientFromEnv() (*Client, error) {
	authURL := os.Getenv("OS_AUTH_URL")
	username := os.Getenv("OS_USERNAME")
	password := os.Getenv("OS_PASSWORD")
	projectName := os.Getenv("OS_PROJECT_NAME")
	region := os.Getenv("OS_REGION_NAME")
	domainName := os.Getenv("OS_USER_DOMAIN_NAME")

	if authURL == "" || username == "" || password == "" || projectName == "" {
		return nil, fmt.Errorf("missing required OpenStack env vars: OS_AUTH_URL, OS_USERNAME, OS_PASSWORD, OS_PROJECT_NAME")
	}

	return NewClient(authURL, username, password, projectName, region, domainName)
}

// authenticate performs Keystone v3 password authentication.
func authenticate(authURL, username, password, projectName, domainName string) (string, string, error) {
	authReq := map[string]interface{}{
		"auth": map[string]interface{}{
			"identity": map[string]interface{}{
				"methods": []string{"password"},
				"password": map[string]interface{}{
					"user": map[string]interface{}{
						"name":     username,
						"password": password,
						"domain": map[string]interface{}{
							"name": domainName,
						},
					},
				},
			},
			"scope": map[string]interface{}{
				"project": map[string]interface{}{
					"name": projectName,
					"domain": map[string]interface{}{
						"name": domainName,
					},
				},
			},
		},
	}

	body, err := json.Marshal(authReq)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal auth request: %w", err)
	}

	req, err := http.NewRequest("POST", authURL+"/v3/auth/tokens", bytes.NewReader(body))
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Dedicated client with a timeout so a stalled Keystone cannot hang
	// authentication forever (http.DefaultClient has no timeout).
	authClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := authClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to authenticate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", "", fmt.Errorf("authentication failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	token := resp.Header.Get("X-Subject-Token")
	if token == "" {
		return "", "", fmt.Errorf("no auth token in response")
	}

	// Parse response to get project ID
	var respBody map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return "", "", fmt.Errorf("failed to parse auth response: %w", err)
	}

	tokenObj, ok := respBody["token"].(map[string]interface{})
	if !ok {
		return "", "", fmt.Errorf("invalid token response format")
	}

	project, ok := tokenObj["project"].(map[string]interface{})
	if !ok {
		return "", "", fmt.Errorf("no project in token response")
	}

	projectID, ok := project["id"].(string)
	if !ok {
		return "", "", fmt.Errorf("no project ID in token response")
	}

	return token, projectID, nil
}

// ImageInfo represents an OpenStack Glance image.
type ImageInfo struct {
	ID         string
	Name       string
	Status     string
	Size       int64
	DiskFormat string
	CreatedAt  time.Time
}

// VolumeInfo represents an OpenStack Cinder volume.
type VolumeInfo struct {
	ID               string
	Name             string
	Status           string
	Size             int64 // in GB
	AvailabilityZone string
	CreatedAt        time.Time
}

// ServerInfo represents an OpenStack Nova instance.
type ServerInfo struct {
	ID        string
	Name      string
	Status    string
	Flavor    string
	Networks  []string
	CreatedAt time.Time
}

// req makes an authenticated HTTP request to the OpenStack API. The context
// is honored for cancellation/deadlines, and non-2xx responses are converted
// into errors so callers cannot mistake an API failure for an empty result.
func (c *Client) req(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	url := c.endpoint + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Auth-Token", c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		resp.Body.Close()
		return nil, fmt.Errorf("%s %s failed with status %d: %s", method, path, resp.StatusCode, string(respBody))
	}
	return resp, nil
}

// UploadImage uploads a disk image to Glance as a bootable image.
func (c *Client) UploadImage(ctx context.Context, name string, diskData io.Reader, diskFormat string) (*ImageInfo, error) {
	// Step 1: Create image metadata
	createBody := map[string]interface{}{
		"name":             name,
		"disk_format":      diskFormat,
		"container_format": "bare",
		"visibility":       "private",
	}
	body, err := json.Marshal(createBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal image create request: %w", err)
	}

	resp, err := c.req(ctx, "POST", "/v2/images", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("image create failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var imageResp struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Status     string `json:"status"`
		DiskFormat string `json:"disk_format"`
		Size       int64  `json:"size"`
		CreatedAt  string `json:"created_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&imageResp); err != nil {
		return nil, fmt.Errorf("failed to decode image response: %w", err)
	}

	// Step 2: Upload image data
	uploadResp, err := c.req(ctx, "PUT", fmt.Sprintf("/v2/images/%s/file", imageResp.ID), diskData)
	if err != nil {
		return nil, fmt.Errorf("failed to upload image data: %w", err)
	}
	defer uploadResp.Body.Close()

	if uploadResp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(uploadResp.Body)
		return nil, fmt.Errorf("image upload failed with status %d: %s", uploadResp.StatusCode, string(respBody))
	}

	return &ImageInfo{
		ID:         imageResp.ID,
		Name:       imageResp.Name,
		Status:     imageResp.Status,
		Size:       imageResp.Size,
		DiskFormat: imageResp.DiskFormat,
		CreatedAt:  time.Now(),
	}, nil
}

// CreateVolume creates a Cinder volume from an image.
func (c *Client) CreateVolume(ctx context.Context, name string, sizeGB int, imageID string) (*VolumeInfo, error) {
	// In production, this would call Cinder API
	return nil, errors.New("CreateVolume not yet fully implemented - use glance image boot instead")
}

// CreateServer boots a Nova instance from an image.
func (c *Client) CreateServer(ctx context.Context, name, flavorName, imageID string, networks []string) (*ServerInfo, error) {
	createBody := map[string]interface{}{
		"server": map[string]interface{}{
			"name":        name,
			"flavor_name": flavorName,
			"image_id":    imageID,
			"networks":    []map[string]string{},
		},
	}

	// Add networks if specified
	if len(networks) > 0 {
		var nets []map[string]string
		for _, net := range networks {
			nets = append(nets, map[string]string{"uuid": net})
		}
		createBody["server"].(map[string]interface{})["networks"] = nets
	} else {
		createBody["server"].(map[string]interface{})["networks"] = []map[string]string{{"uuid": "auto"}}
	}

	body, err := json.Marshal(createBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal server create request: %w", err)
	}

	resp, err := c.req(ctx, "POST", "/v2.1/"+c.projectID+"/servers", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server create failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var serverResp struct {
		Server struct {
			ID      string                 `json:"id"`
			Name    string                 `json:"name"`
			Status  string                 `json:"status"`
			Flavor  map[string]interface{} `json:"flavor"`
			Created string                 `json:"created"`
		} `json:"server"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&serverResp); err != nil {
		return nil, fmt.Errorf("failed to decode server response: %w", err)
	}

	flavorNameVal := ""
	if serverResp.Server.Flavor != nil {
		if id, ok := serverResp.Server.Flavor["id"].(string); ok {
			flavorNameVal = id
		}
	}

	return &ServerInfo{
		ID:        serverResp.Server.ID,
		Name:      serverResp.Server.Name,
		Status:    serverResp.Server.Status,
		Flavor:    flavorNameVal,
		CreatedAt: time.Now(),
	}, nil
}

// ListImages lists available images in Glance.
func (c *Client) ListImages() ([]ImageInfo, error) {
	resp, err := c.req(context.Background(), "GET", "/v2/images", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list images: %w", err)
	}
	defer resp.Body.Close()

	var imageList struct {
		Images []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			Status     string `json:"status"`
			Size       int64  `json:"size"`
			DiskFormat string `json:"disk_format"`
			CreatedAt  string `json:"created_at"`
		} `json:"images"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&imageList); err != nil {
		return nil, fmt.Errorf("failed to decode image list: %w", err)
	}

	images := make([]ImageInfo, 0, len(imageList.Images))
	for _, img := range imageList.Images {
		images = append(images, ImageInfo{
			ID:         img.ID,
			Name:       img.Name,
			Status:     img.Status,
			Size:       img.Size,
			DiskFormat: img.DiskFormat,
			CreatedAt:  time.Now(),
		})
	}
	return images, nil
}

// ListVolumes lists available volumes in Cinder.
func (c *Client) ListVolumes() ([]VolumeInfo, error) {
	resp, err := c.req(context.Background(), "GET", "/v3/"+c.projectID+"/volumes", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list volumes: %w", err)
	}
	defer resp.Body.Close()

	var volList struct {
		Volumes []struct {
			ID               string `json:"id"`
			Name             string `json:"name"`
			Status           string `json:"status"`
			Size             int    `json:"size"`
			AvailabilityZone string `json:"availability_zone"`
			CreatedAt        string `json:"created_at"`
		} `json:"volumes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&volList); err != nil {
		return nil, fmt.Errorf("failed to decode volume list: %w", err)
	}

	volumes := make([]VolumeInfo, 0, len(volList.Volumes))
	for _, vol := range volList.Volumes {
		volumes = append(volumes, VolumeInfo{
			ID:               vol.ID,
			Name:             vol.Name,
			Status:           vol.Status,
			Size:             int64(vol.Size),
			AvailabilityZone: vol.AvailabilityZone,
			CreatedAt:        time.Now(),
		})
	}
	return volumes, nil
}

// ListServers lists active servers in Nova.
func (c *Client) ListServers() ([]ServerInfo, error) {
	resp, err := c.req(context.Background(), "GET", "/v2.1/"+c.projectID+"/servers/detail", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list servers: %w", err)
	}
	defer resp.Body.Close()

	var serverList struct {
		Servers []struct {
			ID      string                 `json:"id"`
			Name    string                 `json:"name"`
			Status  string                 `json:"status"`
			Flavor  map[string]interface{} `json:"flavor"`
			Created string                 `json:"created"`
		} `json:"servers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&serverList); err != nil {
		return nil, fmt.Errorf("failed to decode server list: %w", err)
	}

	servers := make([]ServerInfo, 0, len(serverList.Servers))
	for _, s := range serverList.Servers {
		flavorName := ""
		if s.Flavor != nil {
			if id, ok := s.Flavor["id"].(string); ok {
				flavorName = id
			}
		}
		servers = append(servers, ServerInfo{
			ID:        s.ID,
			Name:      s.Name,
			Status:    s.Status,
			Flavor:    flavorName,
			CreatedAt: time.Now(),
		})
	}
	return servers, nil
}

// CopyFileToTempFile copies an io.Reader to a temp file and returns the path.
func CopyFileToTempFile(reader io.Reader, prefix string) (string, error) {
	tmpFile, err := os.CreateTemp("", prefix+"-*.img")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer tmpFile.Close()

	if _, err := io.Copy(tmpFile, reader); err != nil {
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("failed to write temp file: %w", err)
	}

	return tmpFile.Name(), nil
}
