// Package codearts2api 是 vendor 树根门面：主 module 唯一消费入口
// （Go internal 可见性强制）。上游 HITZY2002/codearts2api，基线见 MERGE.md。
package codearts2api

import (
	"net/http"
	"time"

	"codearts2api/internal/auth"
	"codearts2api/internal/pool"
	"codearts2api/internal/scheduler"
	"codearts2api/internal/server"
	"codearts2api/internal/upstream"
)

type (
	Auth          = auth.Auth
	Pool          = pool.Pool
	PoolConfig    = pool.Config
	Account       = pool.Account
	Handler       = server.Handler
	ServerConfig  = server.Config
	UpClient      = upstream.Client
	LoginConfig   = upstream.LoginConfig
	Scheduler     = scheduler.Scheduler
	SchedConfig   = scheduler.Config
	CheckinStatus = pool.CheckinStatus
)

var (
	AuthLoadDir     = auth.LoadDir
	PoolNew         = pool.New
	ServerNew       = server.NewHandler
	SchedNew        = scheduler.New
	UpstreamNew     = upstream.New
	DefaultLoginCfg = upstream.DefaultLoginConfig
	BenefitIDs      = upstream.BenefitModelIDs
)

func SetRoutingAllowed(f func(string) bool)     { pool.RoutingAllowed = f }
func SetAccountAddedHook(f func(string))        { pool.AccountAddedHook = f }
func SetClientFactory(f func(string) *UpClient) { pool.ClientFactory = f }
func SetObserveAccount(f func(string))          { pool.ObserveAccount = f }
func SetUnableForce(f func() bool)              { pool.UnableForce = f }
func NewClientWithTransports(short, stream *http.Client, timeout time.Duration) *UpClient {
	c := upstream.New(timeout)
	c.SetTransports(short, stream)
	return c
}
