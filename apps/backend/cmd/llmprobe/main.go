package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/cumbersun/familyup/apps/backend/internal/llm"
)

func main() {
	log.SetFlags(0)
	providerFlag := flag.String("provider", "", "override FAMILYUP_LLM_PROVIDER (mock or nvidia)")
	modelFlag := flag.String("model", "", "override NVIDIA_MODEL")
	flag.Parse()

	cfg, err := llm.ConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if *providerFlag != "" {
		cfg.Provider = *providerFlag
	}
	if *modelFlag != "" {
		cfg.NvidiaModel = *modelFlag
	}

	provider, err := llm.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	result := llm.Probe(context.Background(), provider)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		log.Fatal(err)
	}
	if !result.OK {
		os.Exit(1)
	}
}
