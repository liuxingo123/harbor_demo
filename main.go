package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/viper"

	"harbor_demo/harbor"
)

func main() {
	viper.SetConfigFile("config.yaml")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	baseURL := viper.GetString("harbor.base_url")
	username := viper.GetString("harbor.username")
	password := viper.GetString("harbor.password")

	if username == "" || password == "" {
		log.Fatal("Please set username and password in config.yaml")
	}

	client := harbor.NewClient(baseURL, username, password)

	timestamp := time.Now().Format("20060102_150405")
	outputFile := fmt.Sprintf("harbor_api_output_%s.txt", timestamp)

	f, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	defer f.Close()

	reqURL := fmt.Sprintf("%s/api/v2.0/projects?page=1&page_size=20&public=true", baseURL)
	curlCmd := fmt.Sprintf(`curl -u "%s:<your_password>" "%s"`, username, reqURL)
	writeSection(f, "1. 获取公共项目列表", reqURL, curlCmd, map[string]interface{}{
		"page":      1,
		"page_size": 20,
		"public":    true,
	})

	projects, err := client.GetProjects(1, 20, true)
	if err != nil {
		writeError(f, err)
	} else {
		writeResult(f, projects)
	}

	reqURL = fmt.Sprintf("%s/api/v2.0/projects/library/repositories?page=1&page_size=50", baseURL)
	curlCmd = fmt.Sprintf(`curl -u "%s:<your_password>" "%s"`, username, reqURL)
	writeSection(f, "2. 获取 library 项目的仓库列表", reqURL, curlCmd, map[string]interface{}{
		"project":   "library",
		"page":      1,
		"page_size": 50,
	})

	repos, err := client.GetRepositories("library", 1, 50)
	if err != nil {
		writeError(f, err)
	} else {
		writeResult(f, repos)
	}

	reqURL = fmt.Sprintf("%s/api/v2.0/projects/library/repositories/nginx/artifacts?with_tag=true&with_scan_overview=true&page_size=20", baseURL)
	curlCmd = fmt.Sprintf(`curl -u "%s:<your_password>" "%s"`, username, reqURL)
	writeSection(f, "3. 获取 library/nginx 的镜像标签", reqURL, curlCmd, map[string]interface{}{
		"project":            "library",
		"repository":         "nginx",
		"with_tag":           true,
		"with_scan_overview": true,
		"page_size":          20,
	})

	artifacts, err := client.GetArtifacts("library", "nginx", true, true, 20)
	if err != nil {
		writeError(f, err)
	} else {
		writeResult(f, artifacts)
	}

	reqURL = fmt.Sprintf("%s/service/token?service=harbor-registry&scope=repository:library/nginx:pull", baseURL)
	curlCmd = fmt.Sprintf(`curl -u "%s:<your_password>" "%s"`, username, reqURL)
	writeSection(f, "4. 获取 Token", reqURL, curlCmd, map[string]interface{}{
		"service": "harbor-registry",
		"scope":   "repository:library/nginx:pull",
	})

	token, err := client.GetToken("harbor-registry", "repository:library/nginx:pull")
	if err != nil {
		writeError(f, err)
	} else {
		writeResult(f, token)
	}

	reqURL = fmt.Sprintf("%s/v2/library/nginx/manifests/latest", baseURL)
	curlCmd = fmt.Sprintf(`curl -H "Authorization: Bearer <your_token>" "%s"`, reqURL)
	writeSection(f, "5. 使用 Token 获取 Manifest", reqURL, curlCmd, map[string]interface{}{
		"project":    "library",
		"repository": "nginx",
		"tag":        "latest",
	})

	var manifest *harbor.Manifest
	if token != nil && token.Token != "" {
		manifest, err = client.GetManifest("library", "nginx", "latest", token.Token)
		if err != nil {
			writeError(f, err)
		} else {
			writeResult(f, manifest)
		}
	}

	if token != nil && token.Token != "" && manifest != nil && len(manifest.Layers) > 0 {
		firstLayerDigest := manifest.Layers[0].Digest
		reqURL = fmt.Sprintf("%s/v2/library/nginx/blobs/%s", baseURL, firstLayerDigest)
		curlCmd = fmt.Sprintf(`curl -H "Authorization: Bearer <your_token>" "%s"`, reqURL)
		writeSection(f, "6. 拉取镜像层 (Blob)", reqURL, curlCmd, map[string]interface{}{
			"project":    "library",
			"repository": "nginx",
			"digest":     firstLayerDigest,
		})

		blobData, err := client.GetBlob("library", "nginx", firstLayerDigest, token.Token)
		if err != nil {
			writeError(f, err)
		} else {
			fmt.Fprintf(f, "Blob size: %d bytes\n", len(blobData))
			fmt.Fprintf(f, "First 200 bytes: %x\n", blobData[:min(len(blobData), 200)])

			err := os.MkdirAll("blobs", 0755)
			if err != nil {
				fmt.Fprintf(f, "Error creating blobs directory: %v\n", err)
			} else {
				blobFileName := firstLayerDigest
				if len(blobFileName) > 7 && blobFileName[:7] == "sha256:" {
					blobFileName = blobFileName[7:]
				}
				blobFilePath := fmt.Sprintf("blobs/%s", blobFileName)
				err = os.WriteFile(blobFilePath, blobData, 0644)
				if err != nil {
					fmt.Fprintf(f, "Error saving blob to file: %v\n", err)
				} else {
					fmt.Fprintf(f, "Blob saved to: %s\n", blobFilePath)
				}
			}
			fmt.Fprintf(f, "\n")
		}
	}

	fmt.Printf("Output written to: %s\n", outputFile)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func writeSection(f *os.File, title, reqURL, curlCmd string, params map[string]interface{}) {
	fmt.Fprintf(f, "========================================\n")
	fmt.Fprintf(f, "%s\n", title)
	fmt.Fprintf(f, "========================================\n")
	fmt.Fprintf(f, "【请求地址】\n")
	fmt.Fprintf(f, "  %s\n", reqURL)
	fmt.Fprintf(f, "\n【Curl 命令】\n")
	fmt.Fprintf(f, "  %s\n", curlCmd)
	fmt.Fprintf(f, "\n【请求参数】\n")
	for key, value := range params {
		fmt.Fprintf(f, "  %s: %v\n", key, value)
	}
	fmt.Fprintf(f, "\n【返回结果】\n")
}

func writeResult(f *os.File, result interface{}) {
	fmt.Fprintf(f, "%s\n\n", harbor.PrettyPrint(result))
}

func writeError(f *os.File, err error) {
	fmt.Fprintf(f, "Error: %v\n\n", err)
}
