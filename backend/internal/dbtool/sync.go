package dbtool

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func (a App) sync(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	confirmed := fs.Bool("confirm-sync", false, "confirm overwriting the destination database")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !*confirmed {
		return errors.New("sync replaces the target database contents; inspect DATABASE_URL_LOCAL and DATABASE_URL_NEON, then pass --confirm-sync to proceed")
	}
	source, destination := strings.TrimSpace(os.Getenv("DATABASE_URL_LOCAL")), strings.TrimSpace(os.Getenv("DATABASE_URL_NEON"))
	if source == "" || destination == "" {
		return errors.New("sync requires both DATABASE_URL_LOCAL and DATABASE_URL_NEON")
	}
	a.printf("Streaming local database dump into Neon. No local dump file will be written.\n")

	dump := exec.CommandContext(ctx, "pg_dump", source)
	dump.Stderr = a.Out.stderr
	reader, err := dump.StdoutPipe()
	if err != nil {
		return err
	}
	restore := exec.CommandContext(ctx, "psql", destination)
	restore.Stdin = reader
	restore.Stdout = a.Out.stdout
	restore.Stderr = a.Out.stderr
	if err := dump.Start(); err != nil {
		return fmt.Errorf("start pg_dump: %w", err)
	}
	if err := restore.Start(); err != nil {
		_ = dump.Process.Kill()
		_ = dump.Wait()
		return fmt.Errorf("start psql: %w", err)
	}
	restoreErr := restore.Wait()
	dumpErr := dump.Wait()
	if dumpErr != nil {
		return fmt.Errorf("pg_dump failed: %w", dumpErr)
	}
	if restoreErr != nil {
		return fmt.Errorf("psql restore failed: %w", restoreErr)
	}
	a.printf("Database sync completed.\n")
	return nil
}
