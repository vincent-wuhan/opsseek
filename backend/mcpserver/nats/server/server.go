package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	natstool "opsseek/backend/tool/nats"
)

const StreamableHTTPPath = "/mcp"
const SSEPath = "/sse"

type Config struct {
	Address, BearerToken string
	CORSEnabled          bool
	Logger               *log.Logger
}

type ToolInfo = natstool.ToolInfo

func AvailableTools() []ToolInfo { return natstool.ListTools() }

func ConfigFromEnv() Config {
	address := os.Getenv("NATS_MCP_HTTP_ADDRESS")
	if strings.TrimSpace(address) == "" {
		address = "0.0.0.0:8819"
	}
	return Config{Address: address, BearerToken: os.Getenv("NATS_MCP_BEARER_TOKEN")}
}

func New(cfg Config) (http.Handler, error) {
	if strings.TrimSpace(cfg.Address) == "" {
		return nil, errors.New("NATS MCP HTTP address must not be empty")
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "opsseek-nats-mcp", Title: "OpsSeek NATS MCP", Description: "只读 NATS 与 JetStream 工具。", Version: "dev"}, nil)
	RegisterTools(server)
	get := func(*http.Request) *mcp.Server { return server }
	stream, sse := mcp.NewStreamableHTTPHandler(get, nil), mcp.NewSSEHandler(get, nil)
	var handler http.Handler = http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case StreamableHTTPPath, StreamableHTTPPath + "/":
			stream.ServeHTTP(writer, request)
		case SSEPath, SSEPath + "/":
			sse.ServeHTTP(writer, request)
		default:
			http.NotFound(writer, request)
		}
	})
	if strings.TrimSpace(cfg.BearerToken) != "" {
		token := []byte(cfg.BearerToken)
		handler = auth.RequireBearerToken(func(_ context.Context, got string, _ *http.Request) (*auth.TokenInfo, error) {
			if !equal(got, token) {
				return nil, auth.ErrInvalidToken
			}
			return &auth.TokenInfo{UserID: "nats-mcp-static-token"}, nil
		}, &auth.RequireBearerTokenOptions{AllowMissingExpiration: true})(handler)
	}
	return handler, nil
}

func equal(got string, want []byte) bool {
	if len(got) != len(want) {
		return false
	}
	var difference byte
	for index := range want {
		difference |= got[index] ^ want[index]
	}
	return difference == 0
}
