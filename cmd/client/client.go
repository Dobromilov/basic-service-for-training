package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type GraphQLResponse struct {
	Data   json.RawMessage `json:"data,omitempty"`
	Errors []GraphQLError  `json:"errors,omitempty"`
}

type GraphQLError struct {
	Message string        `json:"message"`
	Path    []interface{} `json:"path,omitempty"`
}

func BuildPayload(query string, variables map[string]interface{}) map[string]interface{} {
	payload := make(map[string]interface{})
	payload["query"] = query

	if variables != nil && len(variables) > 0 {
		payload["variables"] = variables
	}

	return payload
}

type GraphQLClient struct {
	endpoint string
	client   *http.Client
}

func NewGraphQLClient(endpoint string) *GraphQLClient {
	return &GraphQLClient{
		endpoint: endpoint,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *GraphQLClient) Execute(query string, variables map[string]interface{}) (*GraphQLResponse, error) {
	payload := BuildPayload(query, variables)

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", c.endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var gqlResp GraphQLResponse
	if err := json.Unmarshal(body, &gqlResp); err != nil {
		return nil, fmt.Errorf("failed to parse GraphQL response: %w", err)
	}

	return &gqlResp, nil
}

func (c *GraphQLClient) Query(query string, variables map[string]interface{}) (map[string]interface{}, error) {
	resp, err := c.Execute(query, variables)
	if err != nil {
		return nil, err
	}

	if len(resp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", resp.Errors)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, fmt.Errorf("failed to parse data: %w", err)
	}

	return data, nil
}

func (c *GraphQLClient) Mutate(query string, variables map[string]interface{}) (map[string]interface{}, error) {
	return c.Query(query, variables)
}

func PrintResponse(operation string, data map[string]interface{}, err error) {
	fmt.Printf("\n=== %s ===\n", operation)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Success!\n")
	fmt.Printf("Data: %+v\n", data)
}

func main() {
	client := NewGraphQLClient("http://localhost:8219/graphql")

	fmt.Println("Client")
	fmt.Println("==========")

	getAllTasksQuery := `
		query {
			tasks {
				id
				name
				completed
			}
		}
	`

	data, err := client.Query(getAllTasksQuery, nil)
	PrintResponse("Query: Get All Tasks", data, err)

	createTaskQuery := `
		mutation CreateTask($input: CreateTaskInput!) {
			createTask(input: $input) {
				id
				name
				completed
			}
		}
	`

	createVariables := map[string]interface{}{
		"input": map[string]interface{}{
			"name":      "Learn Go GraphQL",
			"completed": "False",
		},
	}

	data, err = client.Mutate(createTaskQuery, createVariables)
	PrintResponse("Mutation: Create Task", data, err)

	getTaskQuery := `
		query GetTask($id: ID!) {
			task(id: $id) {
				id
				name
				completed
			}
		}
	`

	getVariables := map[string]interface{}{
		"id": "1",
	}

	data, err = client.Query(getTaskQuery, getVariables)
	PrintResponse("Query: Get Task by ID", data, err)

	updateTaskQuery := `
		mutation UpdateTask($id: ID!, $input: UpdateTaskInput!) {
			updateTask(id: $id, input: $input) {
				id
				name
				completed
			}
		}
	`

	updateVariables := map[string]interface{}{
		"id": "1",
		"input": map[string]interface{}{
			"completed": "True",
		},
	}

	data, err = client.Mutate(updateTaskQuery, updateVariables)
	PrintResponse("Mutation: Update Task", data, err)

	data, err = client.Query(getAllTasksQuery, nil)
	PrintResponse("Query: Get All Tasks (after update)", data, err)

	deleteTaskQuery := `
		mutation DeleteTask($id: ID!) {
			deleteTask(id: $id)
		}
	`

	deleteVariables := map[string]interface{}{
		"id": "1",
	}

	data, err = client.Mutate(deleteTaskQuery, deleteVariables)
	PrintResponse("Mutation: Delete Task", data, err)

	data, err = client.Query(getAllTasksQuery, nil)
	PrintResponse("Query: Get All Tasks (final)", data, err)

	fmt.Println("\n=== Testing Error Handling ===")
	invalidQuery := `
		query {
			tasks {
				id
				nonExistentField
			}
		}
	`

	data, err = client.Query(invalidQuery, nil)
	PrintResponse("Query: Invalid Field (should fail)", data, err)
}
