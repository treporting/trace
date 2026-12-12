package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// options holds the configuration read from the command line.
type options struct {
	host         string
	organization string
	http         string
	viewer       string
}

// @implements SR_14@2.1.1, SR_18@1.1.1, SR_19@1.1.1
func parseOptions(args []string, output io.Writer) (options, error) {

	var o options
	set := flag.NewFlagSet("mcp-trace", flag.ContinueOnError)
	set.SetOutput(output)
	set.StringVar(&o.host, "host", "http://localhost:8086", "base url of reporter-trace")
	set.StringVar(&o.organization, "organization", "", "the organization every call is asked for")
	set.StringVar(&o.viewer, "viewer", "", "url of viewer-trace over the same reporter, told to the agent")
	set.StringVar(&o.http, "http", "", "address to serve http on instead of stdio")
	if err := set.Parse(args); err != nil {
		return o, err
	}
	if o.organization == "" {
		return o, fmt.Errorf("-organization is required: the agent never names it")
	}
	return o, nil
}

func newServer(r *reporter, viewer string) *mcp.Server {

	server := mcp.NewServer(&mcp.Implementation{Name: "mcp-trace", Version: "0.1.0"},
		&mcp.ServerOptions{Instructions: instructionsFor(viewer)})
	addTools(server, r)
	return server
}

// httpHandler serves the server over streamable http.
//
//	Stateless and plain json: no session to lose when a free instance sleeps,
//	and no stream for a proxy in front of it to buffer - the tools answer
//	once, so there is nothing to stream.
//
//	The sdk refuses a request that reaches the loopback with a host that is
//	not one (dns rebinding), so a proxy in front of it sends its own host.
//
// @implements SR_18@1.1.1
func httpHandler(server *mcp.Server) http.Handler {

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

// main serves over stdio, or over http where -http names an address.
//
//	stdio is for real data, which is highly confidential: the process is
//	started by the agent's client on the same machine and nothing leaves it.
//	http serves where no client of the assistant runs on the same machine.
//	Logging goes to stderr, stdout is the protocol.
func main() {

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	o, err := parseOptions(os.Args[1:], os.Stderr)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(2)
	}

	server := newServer(newReporter(o.host, o.organization), o.viewer)
	if o.http != "" {
		logger.Info("serving http", "address", o.http, "reporter", o.host)
		web := &http.Server{Addr: o.http, Handler: httpHandler(server), ReadHeaderTimeout: 10 * time.Second}
		err = web.ListenAndServe()
	} else {
		err = server.Run(context.Background(), &mcp.StdioTransport{})
	}
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
