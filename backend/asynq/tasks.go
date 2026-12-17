package tasks

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/redis/go-redis/v9"
	"google.golang.org/genai"
)

const (
	TypeAnalyzeMaterials = "analyze:materials"
)

type geminiPayload struct {
	Rows        []string `json:"rows"`
	IsVariation bool     `json:"isVariation"`
	ID          string   `json:"id"`
}

type Materials struct {
	ProductCode string  `json:"product_code"`
	Date        string  `json:"date"`
	Supplier    string  `json:"supplier"`
	Invoice     string  `json:"invoice"`
	Quantity    int     `json:"quantity"`
	Description string  `json:"description"`
	UnitPrice   float64 `json:"unit_price"`
	Total       float64 `json:"total"`
	TotalIncGST bool    `json:"total_inc_gst"`
	Markup      float64 `json:"markup"`
	IsVariation bool    `json:"isVariation"`
}

type MaterialsResponse struct {
	Materials []Materials `json:"materials"`
}

type MaterialsDatabase struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	ProjectID   string    `json:"project_id"`
	Supplier    string    `json:"supplier"`
	Invoice     string    `json:"invoice"`
	ProductCode string    `json:"product_code"`
	Quantity    int       `json:"quantity"`
	Description string    `json:"description"`
	UnitPrice   float64   `json:"unit_price"`
	NetPrice    float64   `json:"net_price"`
	Gst         float64   `json:"gst"`
	Total       float64   `json:"total"`
	Date        time.Time `json:"date"`
	Temporary   bool      `json:"temporary"`
	TemporaryID string    `json:"temporary_id"`
}

func NewMaterialsTask(rows []string, isVariation bool, id string) (*asynq.Task, error) { //cus we're gonna pass things into this function
	payload, err := json.Marshal(geminiPayload{
		Rows:        rows,
		IsVariation: isVariation,
		ID:          id,
	})
	if err != nil {
		log.Println("Error compiling the payload structs into 1 object in tasks.go: ", err.Error())
	}
	return asynq.NewTask(TypeAnalyzeMaterials, payload), nil
}

func HandleMaterialsTask(db *pgxpool.Pool, rdb *redis.Client) asynq.HandlerFunc { //need to turn this into a handlerfunc cus we're gonna pass db into this so that it won't have to keep opening a new pool every task
	return func(ctx context.Context, t *asynq.Task) error {
		var p geminiPayload
		var stringMessage string
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			log.Println("Error unmarshalling payload into the variable p: ", err.Error())
		}
		var apiKey = os.Getenv("GEMINI_API_KEY")
		ctx = context.Background()
		client, err := genai.NewClient(ctx, &genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		})
		if err != nil {
			log.Fatal(err)
		}
		chat, err := client.Chats.Create(ctx, "gemini-3.5-flash-lite", nil, nil)
		if err != nil {
			log.Fatal(err)
		}
		length := len(p.Rows)
		values := p.Rows
		if length == 0 {
			log.Println("No material rows supplied")
			return nil
		}
		increments := (length + 14) / 15
		var wg sync.WaitGroup
		for i := 0; i < length; i += increments { //GOOD
			wg.Add(1)
			go func(id int) { //good
				defer wg.Done()
				end := i + increments
				if end > length { //good
					end = length
				}
				chunk := strings.Join(values[i:end], "\n")
				ai_response, err := chat.SendMessage( //good
					ctx,
					genai.Part{ //good
						Text: `Extract materials data from a spreadsheet and return it as raw JSON.
						INPUT:
						- "Spreadsheet Cells": the line items to extract, one non-empty cell per line in the format "Row: r Col: c Value: v".
						- "Reference Rows" and "End Rows": context only. Never turn these into entries in the "materials" array.
						RULES:
						1. Use the header row in "Spreadsheet Cells" to work out which column holds each field.
						2. Output exactly one object in "materials" for every data row in "Spreadsheet Cells".
						3. Skip header rows, blank rows, and summary rows (subtotals, totals, grand totals).
						4. Read "markup" from "Reference Rows" or "End Rows". It is a single overall percentage; apply the same value to every item as a plain number (e.g. 35 or 35.99), without the % sign.
						5. "total_inc_gst" is true if the total column header says it includes GST (e.g. "Total Inc GST"), otherwise false. Use the same value for every item.
						6. Only fill a field from the column whose header clearly matches it. Never shift, guess, or borrow values from neighbouring columns.
						7. If a field is missing, use "" for strings and 0 for numbers. Never output null and never leave out a key.
						8. Numbers must be plain JSON numbers: no currency symbols, commas, or quotes.
						OUTPUT FORMAT (return exactly this shape and nothing else):
						{"materials":[
							{
								"product_code": string
								"date": string
								"supplier": string
								"invoice": string
								"quantity": integer
								"description": string
								"unit_price": number
								"total": number
								"total_inc_gst": bool
								"markup": number
							}
						]}
						Do not wrap the output in Markdown code fences (no ` + "```json" + `). Return raw JSON only.
						Reference Rows: ` + strings.Join(values[0:min(5, length)], "\n") + `

						End Rows: ` + strings.Join(values[max(length-5, 0):], "\n") + `

						Spreadsheet Cells: ` + chunk,
					},
				)
				if ai_response != nil {
					stringMessage = ai_response.Text()
				}
				if err != nil {
					log.Println("Error querying Gemini.. Switching to OpenAI")
					if err := godotenv.Load(); err != nil {
						log.Println("Error loading env for OpenAI: ", err.Error()) //good
					}
					client := openai.NewClient()
					resp, err := client.Responses.New(context.TODO(), responses.ResponseNewParams{ //good
						Model: "nvidia/nemotron-3-ultra-550b-a55b",
						Input: responses.ResponseNewParamsInputUnion{OfString: openai.String( //good {()}
							`Extract materials data from a spreadsheet and return it as raw JSON.
							INPUT:
							- "Spreadsheet Cells": the line items to extract, one non-empty cell per line in the format "Row: r Col: c Value: v".
							- "Reference Rows" and "End Rows": context only. Never turn these into entries in the "materials" array.
							RULES:
							1. Use the header row in "Spreadsheet Cells" to work out which column holds each field.
							2. Output exactly one object in "materials" for every data row in "Spreadsheet Cells".
							3. Skip header rows, blank rows, and summary rows (subtotals, totals, grand totals).
							4. Read "markup" from "Reference Rows" or "End Rows". It is a single overall percentage; apply the same value to every item as a plain number (e.g. 35 or 35.99), without the % sign.
							5. "total_inc_gst" is true if the total column header says it includes GST (e.g. "Total Inc GST"), otherwise false. Use the same value for every item.
							6. Only fill a field from the column whose header clearly matches it. Never shift, guess, or borrow values from neighbouring columns.
							7. If a field is missing, use "" for strings and 0 for numbers. Never output null and never leave out a key.
							8. Numbers must be plain JSON numbers: no currency symbols, commas, or quotes.
							OUTPUT FORMAT (return exactly this shape and nothing else):
							{"materials":[
								{
									"product_code": string
									"date": string
									"supplier": string
									"invoice": string
									"quantity": integer
									"description": string
									"unit_price": number
									"total": number
									"total_inc_gst": bool
									"markup": number
								}
							]}
							Do not wrap the output in Markdown code fences (no ` + "```json" + `). Return raw JSON only.
							Reference Rows: ` + strings.Join(values[0:min(5, length)], "\n") + `

							End Rows: ` + strings.Join(values[max(length-5, 0):], "\n") + `

							Spreadsheet Cells: ` + chunk,
						)},
					})
					if err != nil {
						log.Println("Error querying OpenAI: ", err.Error())
					}
					stringMessage = resp.OutputText()
				}
			}(i)
		}
		wg.Wait()
		var response MaterialsResponse
		if err := json.Unmarshal([]byte(stringMessage), &response); err != nil {
			log.Println("Error unmarshalling AI response: ", err.Error())
		}
		return nil
	}
}
