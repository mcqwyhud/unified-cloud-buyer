package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

)

const version = "0.1.0-dev"

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}

	switch args[0] {
	case "version":
		_, err := fmt.Fprintln(stdout, version)
		return err
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q; run 'buyer help'", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "统一云商（Unified Cloud Buyer）")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "用法:")
	fmt.Fprintln(w, "  buyer version")
	fmt.Fprintln(w, "  buyer serve [--listen 127.0.0.1:8080]")
	fmt.Fprintln(w, "  buyer help")
}
