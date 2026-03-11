package main

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"time"
)

const rsyncCommand = "rsync"
const rsyncDefaultOptions = "-avh --progress"

type RsyncCommand string

func rsyncer(ctx context.Context, source string, target string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd, err := exec.Command(rsyncCommand, rsyncDefaultOptions, source, target).Output()
	if err != nil {
		slog.Error("Failed to execute rsync command", "error", err)
	} else {
		slog.Info("Rsync command executed successfully\n Output:\n")
		fmt.Printf("%s", string(cmd))
	}
}

func executeRsyncCommand(ctx context.Context, source string, target string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd, err := exec.Command(rsyncCommand, rsyncDefaultOptions, source, target).Output()
	if err != nil {
		slog.Error("Failed to execute rsync command", "error", err)
	} else {
		slog.Info("Rsync command executed successfully\n Output:\n")
		fmt.Printf("%s", string(cmd))
	}
	return nil
}
