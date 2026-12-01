package app

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
	"technitium-cli/internal/api"
	"technitium-cli/internal/config"
	"technitium-cli/internal/output"
)

type options struct {
	configPath, profile, server, token, format string
	timeout                                    time.Duration
	insecure                                   bool
}

func Command() *cli.Command {
	var o options
	defaultConfig, _ := config.DefaultPath()
	root := &cli.Command{
		Name: "technitium-cli", Usage: "Manage Technitium DNS Server", Version: "0.1.0-dev",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "config", Value: defaultConfig, Destination: &o.configPath, Sources: cli.EnvVars("TECHNITIUM_CONFIG"), Usage: "configuration file"},
			&cli.StringFlag{Name: "profile", Destination: &o.profile, Sources: cli.EnvVars("TECHNITIUM_PROFILE"), Usage: "profile name"},
			&cli.StringFlag{Name: "server", Destination: &o.server, Sources: cli.EnvVars("TECHNITIUM_SERVER"), Usage: "server URL"},
			&cli.StringFlag{Name: "token", Destination: &o.token, Sources: cli.EnvVars("TECHNITIUM_TOKEN"), Usage: "API token"},
			&cli.DurationFlag{Name: "timeout", Value: 30 * time.Second, Destination: &o.timeout, Sources: cli.EnvVars("TECHNITIUM_TIMEOUT")},
			&cli.BoolFlag{Name: "insecure", Destination: &o.insecure, Usage: "skip TLS certificate verification"},
			&cli.StringFlag{Name: "format", Aliases: []string{"o"}, Value: "json", Destination: &o.format, Usage: "output format: json or compact-json"},
		},
	}
	root.Commands = []*cli.Command{profileCommand(&o), apiCommand(&o)}
	for _, group := range endpointGroups() {
		root.Commands = append(root.Commands, groupCommand(&o, group))
	}
	return root
}

func resolve(o *options) (*api.Client, error) {
	server, token, insecure := o.server, o.token, o.insecure
	cfg, err := config.Load(o.configPath)
	if err != nil {
		return nil, err
	}
	name := o.profile
	if name == "" {
		name = cfg.CurrentProfile
	}
	if name != "" {
		p, ok := cfg.Profiles[name]
		if !ok {
			return nil, fmt.Errorf("profile %q not found", name)
		}
		if server == "" {
			server = p.Server
		}
		if token == "" {
			token, err = config.ResolveToken(p)
			if err != nil {
				return nil, fmt.Errorf("profile %q: %w", name, err)
			}
		}
		if !o.insecure {
			insecure = p.Insecure
		}
	}
	return api.New(api.Options{Server: server, Token: token, Timeout: o.timeout, Insecure: insecure})
}

func apiCommand(o *options) *cli.Command {
	run := func(method string) cli.ActionFunc {
		return func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 1 {
				return cli.Exit("exactly one API endpoint is required", 2)
			}
			params := url.Values{}
			for _, item := range cmd.StringSlice("data") {
				k, v, ok := strings.Cut(item, "=")
				if !ok || k == "" {
					return cli.Exit("--data must be key=value", 2)
				}
				params.Add(k, v)
			}
			c, err := resolve(o)
			if err != nil {
				return err
			}
			data, err := c.Do(ctx, method, cmd.Args().First(), params)
			if err != nil {
				return err
			}
			return output.JSON(os.Stdout, data, o.format == "compact-json")
		}
	}
	common := func() []cli.Flag {
		return []cli.Flag{&cli.StringSliceFlag{Name: "data", Aliases: []string{"d"}, Usage: "API parameter as key=value (repeatable)"}}
	}
	return &cli.Command{Name: "api", Usage: "call any documented API endpoint", Commands: []*cli.Command{
		{Name: "get", ArgsUsage: "<endpoint>", Flags: common(), Action: run(http.MethodGet)},
		{Name: "post", ArgsUsage: "<endpoint>", Flags: common(), Action: run(http.MethodPost)},
	}}
}

func profileCommand(o *options) *cli.Command {
	return &cli.Command{Name: "profile", Usage: "manage server profiles", Commands: []*cli.Command{
		{Name: "list", Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg, err := config.Load(o.configPath)
			if err != nil {
				return err
			}
			names := make([]string, 0, len(cfg.Profiles))
			for n := range cfg.Profiles {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				marker := " "
				if n == cfg.CurrentProfile {
					marker = "*"
				}
				fmt.Fprintf(os.Stdout, "%s %s\n", marker, n)
			}
			return nil
		}},
		{Name: "use", ArgsUsage: "<name>", Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 1 {
				return cli.Exit("profile name required", 2)
			}
			cfg, err := config.Load(o.configPath)
			if err != nil {
				return err
			}
			name := cmd.Args().First()
			if _, ok := cfg.Profiles[name]; !ok {
				return fmt.Errorf("profile %q not found", name)
			}
			cfg.CurrentProfile = name
			return config.Save(o.configPath, cfg)
		}},
		{Name: "set", ArgsUsage: "<name>", Flags: []cli.Flag{&cli.StringFlag{Name: "server", Required: true}, &cli.StringFlag{Name: "token-env"}, &cli.StringFlag{Name: "token"}, &cli.BoolFlag{Name: "insecure"}}, Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 1 {
				return cli.Exit("profile name required", 2)
			}
			if cmd.String("token") == "" && cmd.String("token-env") == "" {
				return cli.Exit("--token or --token-env is required", 2)
			}
			cfg, err := config.Load(o.configPath)
			if err != nil {
				return err
			}
			cfg.Profiles[cmd.Args().First()] = config.Profile{Server: cmd.String("server"), Token: cmd.String("token"), TokenEnv: cmd.String("token-env"), Insecure: cmd.Bool("insecure")}
			return config.Save(o.configPath, cfg)
		}},
		{Name: "delete", ArgsUsage: "<name>", Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 1 {
				return cli.Exit("profile name required", 2)
			}
			cfg, err := config.Load(o.configPath)
			if err != nil {
				return err
			}
			name := cmd.Args().First()
			delete(cfg.Profiles, name)
			if cfg.CurrentProfile == name {
				cfg.CurrentProfile = ""
			}
			return config.Save(o.configPath, cfg)
		}},
	}}
}

type group struct {
	name      string
	prefix    string
	endpoints []string
}

func groupCommand(o *options, g group) *cli.Command {
	children := make([]*cli.Command, 0, len(g.endpoints))
	for _, ep := range g.endpoints {
		endpoint := ep
		action := strings.TrimPrefix(endpoint, g.prefix+"/")
		children = append(children, &cli.Command{Name: strings.ReplaceAll(action, "/", "-"), Usage: "call /api/" + endpoint, Flags: []cli.Flag{&cli.StringSliceFlag{Name: "data", Aliases: []string{"d"}}}, Action: func(ctx context.Context, cmd *cli.Command) error {
			params := url.Values{}
			for _, p := range cmd.StringSlice("data") {
				k, v, ok := strings.Cut(p, "=")
				if !ok {
					return cli.Exit("--data must be key=value", 2)
				}
				params.Add(k, v)
			}
			c, err := resolve(o)
			if err != nil {
				return err
			}
			method := http.MethodGet
			if isMutation(action) {
				method = http.MethodPost
			}
			data, err := c.Do(ctx, method, endpoint, params)
			if err != nil {
				return err
			}
			return output.JSON(os.Stdout, data, o.format == "compact-json")
		}})
	}
	return &cli.Command{Name: g.name, Usage: "Technitium " + g.name + " API", Commands: children}
}
func isMutation(s string) bool {
	for _, p := range []string{"set", "add", "create", "delete", "update", "enable", "disable", "flush", "clear", "import", "restore", "backup", "start", "stop", "resync", "refresh"} {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func endpointGroups() []group {
	return []group{
		{"dashboard", "dashboard", []string{"dashboard/stats", "dashboard/stats/getTop", "dashboard/stats/getQueryLogs"}},
		{"settings", "settings", []string{"settings/get", "settings/set", "settings/getDefaultTSIGKeyName", "settings/forceUpdateBlockLists"}},
		{"zones", "zones", []string{"zones/list", "zones/create", "zones/import", "zones/clone", "zones/convert", "zones/enable", "zones/disable", "zones/delete", "zones/resync", "zones/options/get", "zones/options/set", "zones/export"}},
		{"zones-records", "zones/records", []string{"zones/records/get", "zones/records/add", "zones/records/update", "zones/records/delete"}},
		{"cache", "cache", []string{"cache/list", "cache/delete", "cache/flush"}},
		{"dns-client", "dnsClient", []string{"dnsClient/resolve"}},
		{"apps", "apps", []string{"apps/list", "apps/downloadAndInstall", "apps/install", "apps/uninstall", "apps/update", "apps/config/get", "apps/config/set"}},
		{"blocking", "blocking", []string{"blocking/get", "blocking/set", "blocking/enable", "blocking/disable"}},
		{"logs", "logs", []string{"logs/list", "logs/download", "logs/delete", "logs/deleteAll", "logs/query"}},
		{"users", "users", []string{"users/list", "users/create", "users/get", "users/set", "users/delete", "users/setPassword", "users/createToken", "users/deleteToken"}},
		{"groups", "groups", []string{"groups/list", "groups/create", "groups/get", "groups/set", "groups/delete"}},
		{"permissions", "permissions", []string{"permissions/list", "permissions/get", "permissions/set"}},
		{"dhcp", "dhcp", []string{"dhcp/scopes/list", "dhcp/scopes/get", "dhcp/scopes/set", "dhcp/scopes/enable", "dhcp/scopes/disable", "dhcp/scopes/delete", "dhcp/leases/list", "dhcp/leases/convertToReserved", "dhcp/leases/convertToDynamic"}},
		{"cluster", "cluster", []string{"cluster/state", "cluster/config/get", "cluster/config/set", "cluster/nodes/list", "cluster/nodes/remove"}},
	}
}
