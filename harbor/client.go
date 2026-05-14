package harbor

import (
	"crypto/tls"
	"encoding/json"
	"fmt"

	"github.com/go-resty/resty/v2"
)

type Client struct {
	client   *resty.Client
	baseURL  string
	username string
	password string
}

func NewClient(baseURL, username, password string) *Client {
	client := resty.New()
	client.SetBasicAuth(username, password)
	client.SetBaseURL(baseURL)
	client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	return &Client{
		client:   client,
		baseURL:  baseURL,
		username: username,
		password: password,
	}
}

type Project struct {
	ProjectID    int    `json:"project_id"`
	Name         string `json:"name"`
	RegistryID   int    `json:"registry_id"`
	RepoCount    int    `json:"repo_count"`
	CreationTime string `json:"creation_time"`
	UpdateTime   string `json:"update_time"`
}

func (c *Client) GetProjects(page, pageSize int, isPublic bool) ([]Project, error) {
	var projects []Project
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"page":      fmt.Sprintf("%d", page),
			"page_size": fmt.Sprintf("%d", pageSize),
			"public":    fmt.Sprintf("%t", isPublic),
		}).
		SetResult(&projects).
		Get("/api/v2.0/projects")

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to get projects: %s", resp.String())
	}

	return projects, nil
}

type Repository struct {
	ArtifactCount int    `json:"artifact_count"`
	CreationTime  string `json:"creation_time"`
	ID            int    `json:"id"`
	Name          string `json:"name"`
	ProjectID     int    `json:"project_id"`
	UpdateTime    string `json:"update_time"`
}

func (c *Client) GetRepositories(projectName string, page, pageSize int) ([]Repository, error) {
	var repos []Repository
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"page":      fmt.Sprintf("%d", page),
			"page_size": fmt.Sprintf("%d", pageSize),
		}).
		SetResult(&repos).
		Get(fmt.Sprintf("/api/v2.0/projects/%s/repositories", projectName))

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to get repositories: %s", resp.String())
	}

	return repos, nil
}

type Artifact struct {
	ID   int   `json:"id"`
	Tags []Tag `json:"tags"`
}

type Tag struct {
	Name         string `json:"name"`
	ArtifactID   int    `json:"artifact_id"`
	Digest       string `json:"digest"`
	CreationTime string `json:"creation_time"`
}

func (c *Client) GetArtifacts(projectName, repoName string, withTag, withScanOverview bool, pageSize int) ([]Artifact, error) {
	var artifacts []Artifact
	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"with_tag":           fmt.Sprintf("%t", withTag),
			"with_scan_overview": fmt.Sprintf("%t", withScanOverview),
			"page_size":          fmt.Sprintf("%d", pageSize),
		}).
		SetResult(&artifacts).
		Get(fmt.Sprintf("/api/v2.0/projects/%s/repositories/%s/artifacts", projectName, repoName))

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to get artifacts: %s", resp.String())
	}

	return artifacts, nil
}

type TokenResponse struct {
	Token       string `json:"token"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	IssuedAt    string `json:"issued_at"`
}

type Manifest struct {
	SchemaVersion int               `json:"schemaVersion"`
	MediaType     string            `json:"mediaType"`
	Config        ConfigDescriptor  `json:"config"`
	Layers        []LayerDescriptor `json:"layers"`
	Annotations   map[string]string `json:"annotations,omitempty"`
}

type ConfigDescriptor struct {
	MediaType string `json:"mediaType"`
	Size      int    `json:"size"`
	Digest    string `json:"digest"`
}

type LayerDescriptor struct {
	MediaType   string            `json:"mediaType"`
	Size        int               `json:"size"`
	Digest      string            `json:"digest"`
	Urls        []string          `json:"urls,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

func (c *Client) GetToken(service, scope string) (*TokenResponse, error) {
	tokenClient := resty.New()
	tokenClient.SetBasicAuth(c.username, c.password)
	tokenClient.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	var token TokenResponse
	resp, err := tokenClient.R().
		SetQueryParams(map[string]string{
			"service": service,
			"scope":   scope,
		}).
		SetResult(&token).
		Get(c.baseURL + "/service/token")

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to get token: %s", resp.String())
	}

	return &token, nil
}

func (c *Client) GetManifest(projectName, repoName, tag string, token string) (*Manifest, error) {
	manifestClient := resty.New()
	manifestClient.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	var manifest Manifest
	resp, err := manifestClient.R().
		SetHeader("Authorization", "Bearer "+token).
		SetResult(&manifest).
		Get(fmt.Sprintf("%s/v2/%s/%s/manifests/%s", c.baseURL, projectName, repoName, tag))

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to get manifest: %s", resp.String())
	}

	return &manifest, nil
}

func (c *Client) GetBlob(projectName, repoName, digest string, token string) ([]byte, error) {
	blobClient := resty.New()
	blobClient.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	resp, err := blobClient.R().
		SetHeader("Authorization", "Bearer "+token).
		Get(fmt.Sprintf("%s/v2/%s/%s/blobs/%s", c.baseURL, projectName, repoName, digest))

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to get blob: %s", resp.String())
	}

	return resp.Body(), nil
}

func PrettyPrint(data interface{}) string {
	jsonBytes, _ := json.MarshalIndent(data, "", "  ")
	return string(jsonBytes)
}
