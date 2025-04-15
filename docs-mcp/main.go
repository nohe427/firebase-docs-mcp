// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	colly "github.com/gocolly/colly/v2"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	_ "github.com/mattn/go-sqlite3"
)

var GEMINIPRO25 string = "gemini-2.5-pro-preview-03-25"

type GenerateResponse struct {
	Markdown string `json:"markdown"`
}

type AI struct {
	Client *genai.Client
	Model  *genai.GenerativeModel
}

func setupDB() *sql.DB {
	sqlite_vec.Auto()
	db, err := sql.Open("sqlite3", fmt.Sprintf("file:%s", filepath.Join(genOutputDir(), "db.sqlite")))
	if err != nil {
		log.Fatalf("sqlite err : %v", err)
	}
	return db
}

func createTable(db *sql.DB) {
	sqlStmt := `
	CREATE VIRTUAL TABLE IF NOT EXISTS content USING vec0(
	  id INTEGER PRIMARY KEY AUTOINCREMENT,
	  source TEXT NOT NULL,
	  text TEXT NOT NULL,
	  embedding float[3072])
	;
	`
	_, err := db.Exec(sqlStmt)
	if err != nil {
		log.Fatalf("%v", err)
	}
}

func (ai *AI) generateEmbedding(t string) ([]float32, error) {
	emMod := ai.Client.EmbeddingModel("gemini-embedding-exp-03-07")
	res, err := emMod.EmbedContent(context.Background(), genai.Text(t))
	if err != nil {
		return nil, fmt.Errorf("could not gen embedding %v", err)
	}
	return res.Embedding.Values, nil
}

func insertIntoContentTable(db *sql.DB, source string, text string, embedding []float32) {
	sqlStmt := `
	INSERT INTO content(source, text, embedding) VALUES (?, ?, ?);
	`
	v, err := sqlite_vec.SerializeFloat32(embedding)
	if err != nil {
		log.Fatalf("could not serialize embedding:%v", err)
	}

	_, err = db.Exec(sqlStmt, source, text, v)
	if err != nil {
		log.Fatalf("could insert embedding:%v", err)
	}
	fmt.Printf("inserted %s into table\n", text)
}

func (ai *AI) generateCache(t string) (*genai.CachedContent, error) {
	content := &genai.CachedContent{
		Model:             "gemini-2.0-flash",
		SystemInstruction: genai.NewUserContent(genai.Text("You are going to parse the HTML provided into a Markdown file that is easily readable in Github styled markdown")),
		Contents:          []*genai.Content{genai.NewUserContent(genai.Text(t))},
		Expiration:        genai.ExpireTimeOrTTL{TTL: 600 * time.Second},
	}
	ctx := context.Background()
	return ai.Client.CreateCachedContent(ctx, content)
}

func SetupAi() *AI {
	ctx := context.Background()
	key := os.Getenv("GENAI_KEY")
	client, err := genai.NewClient(ctx, option.WithAPIKey(key))
	if err != nil {
		log.Fatalf("error %v", err)
	}
	return &AI{Client: client}
}

func (ai *AI) exponentialBackoffGenerate(a int64, m int64, s string) (*genai.GenerateContentResponse, error) {
	ctx := context.Background()
	if a > m {
		return nil, fmt.Errorf("failed to generate")
	}
	model := ai.Client.GenerativeModel(GEMINIPRO25)
	model.ResponseMIMEType = "application/json"
	model.SystemInstruction = genai.NewUserContent(genai.Text("You are going to parse the HTML provided into a Markdown file that is easily readable in Github styled markdown "))
	model.ResponseSchema = &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"markdown": &genai.Schema{Type: genai.TypeString},
			// "page":       &genai.Schema{Type: genai.TypeNumber},
			// "totalPages": &genai.Schema{Type: genai.TypeNumber},
		},
	}
	resp, err := model.GenerateContent(ctx, genai.Text(s))
	if err != nil {
		fmt.Printf("Attempt %v of %v failed. %v\n", a, m, err)
		time.Sleep(20 * time.Second)
		resp, err = ai.exponentialBackoffGenerate(a+1, m, s)
	}
	return resp, err
}

func (ai *AI) parseHtmlToMd(s string) string {
	// cc, err := ai.generateCache(s)
	// cc, err := ai.Client.CreateCachedContent(ctx, s)
	// if err != nil {
	// 	log.Fatalf("err %v", err)
	// }
	// defer ai.Client.DeleteCachedContent(ctx, cc.Name)
	// model := ai.Client.GenerativeModelFromCachedContent(cc)
	resp, err := ai.exponentialBackoffGenerate(1, 15, s)
	if err != nil {
		log.Fatalf("failed to generate content")
	}
	initResp := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
	initResp = strings.TrimPrefix(initResp, "ny\n")
	initResp = strings.TrimPrefix(initResp, "```json")
	initResp = strings.TrimPrefix(initResp, "\n")
	initResp = strings.TrimPrefix(initResp, "```")
	initResp = strings.TrimSuffix(initResp, "```")
	return initResp
}

func checkFileExists(filePath string) bool {
	_, error := os.Stat(filePath)
	return !errors.Is(error, os.ErrNotExist)
}

func genOutputDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("cannot find home : %v", err)
	}
	outputDir := filepath.Join(home, ".indexResp")
	err = os.Mkdir(outputDir, 0o755)
	if !errors.Is(err, os.ErrExist) && err != nil {
		log.Fatalf("could not create output dir")
	}
	return outputDir
}

func genFilePath(file string) string {
	output := filepath.Join(genOutputDir(), file)
	return output
}

func writeResponeToFile(resp string, file string) error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	_, err = f.WriteString(resp)
	defer f.Close()
	return err
}

func (ai *AI) convertMdToChunks(md string, a, m int64) (*genai.GenerateContentResponse, error) {
	ctx := context.Background()
	if a > m {
		return nil, fmt.Errorf("failed to generate")
	}
	model := ai.Client.GenerativeModel(GEMINIPRO25)
	model.ResponseMIMEType = "application/json"
	model.SystemInstruction = genai.NewUserContent(genai.Text("Split this markdown file into an array where each element in the array is a segment of the markdown file that makes sense to pass to an embedding model"))
	model.ResponseSchema = &genai.Schema{
		Type:  genai.TypeArray,
		Items: &genai.Schema{Type: genai.TypeString},
	}

	fmt.Println("converting markdown to chunks")
	resp, err := model.GenerateContent(ctx, genai.Text(md))
	if err != nil {
		fmt.Printf("Attempt %v of %v failed. %v\n", a, m, err)
		time.Sleep(20 * time.Second)
		resp, err = ai.convertMdToChunks(md, a+1, m)
	}
	fmt.Println("returning chunks")
	return resp, err
}

func main() {
	ai := SetupAi()
	db := setupDB()
	defer db.Close()

	createTable(db)

	c := colly.NewCollector()

	c.OnRequest(func(c *colly.Request) {
		fmt.Printf("Visiting %s\n", c.URL.String())
	})

	c.OnHTML("article", func(e *colly.HTMLElement) {
		fmt.Printf("Page loaded %v\n", e.Request.URL.String())
		// fmt.Printf(e.Text)
		// fmt.Printf(e.DOM.Html())
		s, err := e.DOM.Html()
		if err != nil {
			log.Fatalf("cant read dom %v", err)
		}
		urlString := e.Request.URL.String()
		reg := regexp.MustCompile(`[^\w\s]+`)
		fileName := fmt.Sprintf("%s.md", reg.ReplaceAllString(urlString, ""))
		fullPath := genFilePath(fileName)
		// fmt.Printf("%s", fullPath)
		if checkFileExists(fullPath) {
			return
		}
		output := ai.parseHtmlToMd(s)
		// fmt.Printf(output)
		var resultstruct GenerateResponse
		json.Unmarshal([]byte(output), &resultstruct)
		// reU := e.Request.URL.String()
		md := resultstruct.Markdown
		if md != "" {
			writeResponeToFile(resultstruct.Markdown, fullPath)
			resp, err := ai.convertMdToChunks(resultstruct.Markdown, 1, 5)
			if err != nil {
				log.Fatalf("could not load chunks")
			}
			// fmt.Printf("resp.Candidates[0].Content.Parts[0]: %v\n", resp.Candidates[0].Content.Parts[0])
			partZ := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
			// fmt.Printf("resp.Candidates[0].Content.Parts[0]: %v\n", partZ)
			var chunks []string

			json.Unmarshal([]byte(partZ), &chunks)
			for _, v := range chunks {
				fmt.Println(v)
				em, err := ai.generateEmbedding(v)
				if err != nil {
					log.Fatalf("could not generate embedding for chunk %v", v)
				}
				insertIntoContentTable(db, e.Request.URL.String(), v, em)
			}

			return
		}
		output = ai.parseHtmlToMd(s)
		fmt.Printf(output)
		json.Unmarshal([]byte(output), &resultstruct)
		// reU := e.Request.URL.String()
		md = resultstruct.Markdown

		if md != "" {
			writeResponeToFile(resultstruct.Markdown, fullPath)
			resp, err := ai.convertMdToChunks(resultstruct.Markdown, 1, 5)
			if err != nil {
				log.Fatalf("could not load chunks")
			}
			partZ := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
			// fmt.Printf("resp.Candidates[0].Content.Parts[0]: %v\n", partZ)
			var chunks []string

			json.Unmarshal([]byte(partZ), &chunks)
			for _, v := range chunks {
				fmt.Println(v)
			}

		}

	})

	urls := []string{
		"https://firebase.google.com/docs/data-connect/quickstart",
		"https://firebase.google.com/docs/data-connect/quickstart-local",
		"https://firebase.google.com/docs/data-connect/schemas-queries-mutations",
		"https://firebase.google.com/docs/data-connect/authorization-and-security",
		"https://firebase.google.com/docs/data-connect/data-seeding-bulk-operations",
		"https://firebase.google.com/docs/data-connect/web-sdk",
		"https://firebase.google.com/docs/data-connect/android-sdk",
		"https://firebase.google.com/docs/data-connect/ios-sdk",
		"https://firebase.google.com/docs/data-connect/flutter-sdk",
		"https://firebase.google.com/docs/data-connect/data-connect-emulator-suite",
		"https://firebase.google.com/docs/data-connect/manage-schemas-and-connectors",
		"https://firebase.google.com/docs/data-connect/manage-services-and-databases",
		"https://firebase.google.com/docs/data-connect/admin-sdk",
		"https://firebase.google.com/docs/data-connect/solutions-vector-similarity-search",
		"https://firebase.google.com/docs/data-connect/ai-assistance",
		"https://firebase.google.com/docs/reference/data-connect/gql/directive",
		"https://firebase.google.com/docs/reference/data-connect/gql/query",
		"https://firebase.google.com/docs/reference/data-connect/gql/mutation",
		"https://firebase.google.com/docs/reference/data-connect/gql/object",
		"https://firebase.google.com/docs/reference/data-connect/gql/input_object",
		"https://firebase.google.com/docs/reference/data-connect/gql/scalar",
		"https://firebase.google.com/docs/reference/data-connect/gql/enum",
	}

	for _, v := range urls {
		c.Visit(v)
		// time.Sleep(20 * time.Second)
	}
}
