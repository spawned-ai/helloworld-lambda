package main

import (
	"bytes"
	"context"
	"embed"
	"html/template"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

// envPrefix marks variables that should be surfaced on the status page.
const envPrefix = "SPAWNED_ENV_"

//go:embed index.html
var assets embed.FS

var (
	imageRef = "ghcr.io/spawned-ai/helloworld-lambda:dev"
	version  = "dev"
)

var tmpl = template.Must(template.ParseFS(assets, "index.html"))

type envVar struct {
	Key   string
	Value string
}

type pageData struct {
	Function  string
	Image     string
	Time      string
	Server    string
	RequestID string
	Region    string
	Env       []envVar
}

// spawnedEnv collects variables prefixed with envPrefix, trimming the prefix
// for display. Returns nothing when none are set, so the page is unchanged.
func spawnedEnv() []envVar {
	var out []envVar
	for _, e := range os.Environ() {
		k, v, ok := strings.Cut(e, "=")
		if !ok || !strings.HasPrefix(k, envPrefix) {
			continue
		}
		out = append(out, envVar{Key: strings.TrimPrefix(k, envPrefix), Value: v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// handler answers Lambda Function URL / API Gateway HTTP API (payload v2)
// requests. It serves a plaintext health check on /healthz and the status
// page everywhere else.
func handler(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	path := req.RawPath
	if path == "" {
		path = "/"
	}

	if path == "/healthz" {
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/plain; charset=utf-8"},
			Body:       "ok\n",
		}, nil
	}

	requestID := req.RequestContext.RequestID
	function := os.Getenv("AWS_LAMBDA_FUNCTION_NAME")
	if lc, ok := lambdacontext.FromContext(ctx); ok && requestID == "" {
		requestID = lc.AwsRequestID
	}

	data := pageData{
		Function:  function,
		Image:     imageRef,
		Time:      time.Now().UTC().Format(time.RFC3339),
		Server:    "spawned/helloworld-lambda " + version,
		RequestID: requestID,
		Region:    os.Getenv("AWS_REGION"),
		Env:       spawnedEnv(),
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		log.Printf("template execute: %v", err)
		return events.APIGatewayV2HTTPResponse{StatusCode: 500, Body: "internal error\n"}, nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: 200,
		Headers: map[string]string{
			"Content-Type":  "text/html; charset=utf-8",
			"Cache-Control": "no-store",
		},
		Body: buf.String(),
	}, nil
}

func main() {
	log.Printf("helloworld-lambda %s starting", version)
	lambda.Start(handler)
}
