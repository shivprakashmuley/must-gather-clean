package cli

import (
	"fmt"
	"io"

	"github.com/openshift/must-gather-clean/pkg/engine"
	"github.com/openshift/must-gather-clean/pkg/schema"
)

func RunPipe(configPath string, stdin io.Reader, stdout io.Writer) error {
	var config *schema.SchemaJson
	if configPath != "" {
		var err error
		config, err = schema.ReadConfigFromPath(configPath)
		if err != nil {
			return fmt.Errorf("failed to read config at %s: %w", configPath, err)
		}
	}

	return engine.CleanStream(config, stdin, stdout)
}

func Run(configPath string, inputPath string, outputPath string, deleteOutputFolder bool, reportingFolder string, workerCount int) error {
	config, err := schema.ReadConfigFromPath(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config at %s: %w", configPath, err)
	}

	engineConfig := engine.Config{
		Schema:          config,
		InputPath:       inputPath,
		OutputPath:      outputPath,
		ReportingFolder: reportingFolder,
		DeleteOutput:    deleteOutputFolder,
		WorkerCount:     workerCount,
	}

	return engine.Clean(engineConfig)
}
