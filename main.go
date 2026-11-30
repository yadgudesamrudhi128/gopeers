package main

import (
	"flag"
	"fmt"
	"net/netip"
	"os"

	projectsrc "src/src"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "seed":
		runSeed(os.Args[2:])
	case "regular":
		runRegular(os.Args[2:])
	case "coordinator":
		runCoordinator(os.Args[2:])
	default:
		printUsage()
		os.Exit(2)
	}
}

func runSeed(args []string) {
	fs := flag.NewFlagSet("seed", flag.ExitOnError)
	listen := fs.String("listen", "0.0.0.0:9000", "listen address in host:port form")
	coordinatorDest := fs.String("cdest", "", "coordinator address in host:port form")
	filePath := fs.String("file", "", "path to the local .zip file to seed")
	chunkSize := fs.Int64("chunk-size", 64*1024, "chunk size in bytes")
	_ = fs.Parse(args)

	if *filePath == "" {
		_, _ = fmt.Fprintln(os.Stderr, "seed mode requires --file")
		fs.Usage()
		os.Exit(2)
	}

	if *coordinatorDest == "" {
		_, _ = fmt.Fprintln(os.Stderr, "seed mode requires --cdest")
		fs.Usage()
		os.Exit(2)
	}

	addrPort, err := parseAddrPort(*listen)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "invalid --listen: %v\n", err)
		os.Exit(2)
	}

	peer := projectsrc.NewSeedPeer(addrPort.Addr(), addrPort.Port(), *filePath, *chunkSize)
	if peer == nil || peer.File == nil {
		_, _ = fmt.Fprintln(os.Stderr, "failed to initialize seed peer")
		os.Exit(1)
	}

	_, _ = fmt.Printf("Seed peer %s listening on %s\n", peer.ID, addrPort.String())
	peer.StartSeed(*coordinatorDest)
}

func runCoordinator(args []string) {
	fs := flag.NewFlagSet("coordinator", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:9002", "local coordinator identity in host:port form")
	_ = fs.Parse(args)

	parsedDest, err := parseAddrPort(*listen)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "invalid --listen: %v\n", err)
		os.Exit(2)
	}
	coordinator := projectsrc.NewCoordinator(parsedDest.Addr(), parsedDest.Port())

	_, _ = fmt.Printf("Coordinator listening on %s\n", parsedDest.String())
	coordinator.StartCoordinator()
}

func runRegular(args []string) {
	fs := flag.NewFlagSet("regular", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:9001", "local peer identity in host:port form")
	coordinatorDest := fs.String("cdest", "", "coordinator address in host:port form")
	filename := fs.String("filename", "download.zip", "file name to request and write")
	outputDir := fs.String("output-dir", ".", "target output directory")
	chunkSize := fs.Int64("chunk-size", 64*1024, "chunk size in bytes")
	altruistic := fs.Bool("altruistic", false, "whether this peer stays to upload after completion")
	_ = fs.Parse(args)

	if *coordinatorDest == "" {
		_, _ = fmt.Fprintln(os.Stderr, "regular mode requires --cdest")
		fs.Usage()
		os.Exit(2)
	}

	addrPort, err := parseAddrPort(*listen)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "invalid --listen: %v\n", err)
		os.Exit(2)
	}

	peer := projectsrc.NewRegularPeer(
		addrPort.Addr(),
		addrPort.Port(),
		*filename,
		*outputDir,
		0,
		*chunkSize,
		*altruistic,
	)
	if peer == nil || peer.File == nil {
		_, _ = fmt.Fprintln(os.Stderr, "failed to initialize regular peer")
		os.Exit(1)
	}

	if err := peer.StartRegular(*coordinatorDest); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "regular mode failed: %v\n", err)
		os.Exit(1)
	}
	_, _ = fmt.Printf("Regular peer %s connected to coordinator\n", peer.ID)
}

func parseAddrPort(value string) (netip.AddrPort, error) {
	addrPort, err := netip.ParseAddrPort(value)
	if err != nil {
		return netip.AddrPort{}, err
	}
	return addrPort, nil
}

func printUsage() {
	_, _ = fmt.Fprintln(os.Stderr, "Usage:")
	_, _ = fmt.Fprintln(os.Stderr, "  go run . coordinator --listen 127.0.0.1:9002")
	_, _ = fmt.Fprintln(os.Stderr, "  go run . seed --listen 127.0.0.1:9000 --cdest 127.0.0.1:9002 --file ./my.zip [--chunk-size 65536]")
	_, _ = fmt.Fprintln(os.Stderr, "  go run . regular --listen 127.0.0.1:9001 --cdest 127.0.0.1:9002 [--filename download.zip --output-dir . --chunk-size 65536 --altruistic=false]")
}
