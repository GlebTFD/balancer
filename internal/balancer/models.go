package balancer

import (
	"net/url"
	"os"

	"github.com/hashicorp/go-hclog"
)

type Backend struct {
	log       hclog.Logger
	Name      string
	TargetURL *url.URL
}

func NewBackend(log hclog.Logger, serverName string, serverPath string) *Backend {
	target, err := url.Parse(serverPath)
	if err != nil {
		log.Error("Error to parse url")
		os.Exit(1)
	}

	return &Backend{
		Name:      serverName,
		TargetURL: target,
	}
}
