package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"
)

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := &cli.Command{
		Name:      "pssh",
		Usage:     "Run commands in parallel on multiple hosts via SSH",
		ArgsUsage: "<command|script file>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "hosts",
				Required: true,
				Usage:    "Path to hosts file (.json, .json5, .jsonl, .yaml, .yml, .toml, or .csv)",
			},
			&cli.StringSliceFlag{
				Name:  "tag",
				Usage: "Filter hosts by tag (can be specified multiple times)",
			},
			&cli.BoolFlag{
				Name:  "sudo",
				Usage: "Run the command with sudo",
			},
			&cli.BoolFlag{
				Name:  "dry-run",
				Usage: "Do not do anything, just print what would be done",
			},
			&cli.IntFlag{
				Name:  "limit",
				Value: -1,
				Usage: "Limit the number of concurrent connections (default: unlimited)",
			},
			&cli.BoolFlag{
				Name:  "no-known-hosts",
				Usage: "Do not check known hosts",
			},
			&cli.DurationFlag{
				Name:  "timeout",
				Value: 20 * time.Second,
				Usage: "SSH dial and auth timeout (does not limit remote command runtime)",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			timeout := c.Duration("timeout")
			if timeout <= 0 {
				return fmt.Errorf("timeout must be positive, got %s", timeout)
			}
			hosts, err := loadHostsFromFile(c.String("hosts"))
			if err != nil {
				return fmt.Errorf("error loading hosts from file %s: %w", c.String("hosts"), err)
			}
			hosts = hosts.FilterByTags(c.StringSlice("tag"))
			isFile := c.Args().Len() == 1 && isFile(c.Args().Get(0))
			var filepath string
			if isFile {
				filepath, err = copyTempFile(c.Args().Get(0))
				if err != nil {
					return fmt.Errorf("error copying temp file: %w", err)
				}
			} else {
				filepath, err = makeTempExecFile([]byte(strings.Join(c.Args().Slice(), " ")))
				if err != nil {
					return fmt.Errorf("error making temp exec file: %w", err)
				}
			}
			defer os.Remove(filepath)
			var m sync.Mutex
			var g errgroup.Group
			g.SetLimit(c.Int("limit"))
			waitDone := make(chan error, 1)
			go func() {
				for i, host := range hosts {
					if err := skipIfInterrupted(ctx); err != nil {
						break
					}
					g.Go(func() error {
						// ponytail: return nil on skip so errgroup doesn't drop real host errors
						if skipIfInterrupted(ctx) != nil {
							return nil
						}
						stdout, stderr, err := sshUploadRunAndCleanup(host, filepath, c.Bool("sudo"), c.Bool("dry-run"), c.Bool("no-known-hosts"), timeout)
						m.Lock()
						defer m.Unlock()
						if len(stdout) > 0 {
							stdout = prefixLines([]byte(hosts[i].Name+": "), stdout)
						}
						if len(stderr) > 0 {
							stderr = prefixLines([]byte(hosts[i].Name+": "), stderr)
						}
						if len(stdout) > 0 {
							os.Stdout.Write(stdout)
						}
						if len(stderr) > 0 {
							os.Stderr.Write(stderr)
						}
						if err != nil {
							slog.Error("host failed", "host", hosts[i].Name, "error", err)
							return fmt.Errorf("error running command on %s: %w", hosts[i].Name, err)
						}
						return nil
					})
				}
				waitDone <- g.Wait()
			}()
			select {
			case err := <-waitDone:
				return finishWait(ctx, err)
			case <-ctx.Done():
				log.Print("interrupt received; waiting for in-progress connections to finish; press Ctrl+C again to force exit (may leave remote temp files)")
				sig := make(chan os.Signal, 1)
				signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
				defer signal.Stop(sig)
				select {
				case err := <-waitDone:
					return finishWait(ctx, err)
				case <-sig:
					_ = os.Remove(filepath)
					os.Exit(130)
					return nil
				}
			}
		},
	}
	return app.Run(ctx, os.Args)
}

func skipIfInterrupted(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func finishWait(ctx context.Context, waitErr error) error {
	if waitErr != nil && !errors.Is(waitErr, context.Canceled) && !errors.Is(waitErr, context.DeadlineExceeded) {
		return fmt.Errorf("error waiting for commands to finish: %w", waitErr)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		return fmt.Errorf("error waiting for commands to finish: %w", waitErr)
	}
	return nil
}

func exitStatus(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return 130
	}
	return 1
}

func main() {
	if err := run(); err != nil {
		if code := exitStatus(err); code != 1 {
			os.Exit(code)
		}
		log.Fatal(err)
	}
}
