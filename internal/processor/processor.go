package processor

import (
	"go-reloaded/internal/pipeline"
	"go-reloaded/internal/transformers"
	"go-reloaded/internal/utils"
)

// Pipeline represents the text processing pipeline
type Pipeline struct {
	stages []func([]pipeline.Token) []pipeline.Token
}

// NewPipeline creates a new pipeline with all transformation stages
func NewPipeline() *Pipeline {
	return &Pipeline{
		stages: []func([]pipeline.Token) []pipeline.Token{
			// Stage 1: Number conversions (hex, bin)
			transformers.ProcessNumberConversions,
			// Stage 2: Case transformations (up, low, cap)
			transformers.ProcessCaseTransformations,
			// Stage 3: Article correction (after case changes)
			transformers.ProcessArticleCorrection,
			// Stage 4: Punctuation formatting
			transformers.ProcessPunctuationFormatting,
			// Stage 5: Quote handling
			transformers.ProcessQuoteFormatting,
			// Stage 6: Final space normalization
			transformers.ProcessSpaceNormalization,
		},
	}
}

// RunPipeline processes text through all pipeline stages
func (p *Pipeline) RunPipeline(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	// Stage 0: Tokenization
	tokens := pipeline.Tokenize(input)

	// Run through all transformation stages
	for _, stage := range p.stages {
		tokens = stage(tokens)
	}

	// Final stage: Rejoin tokens
	return pipeline.RejoinTokens(tokens), nil
}

// ProcessText is a convenience function that creates a pipeline and processes text
func ProcessText(text string) (string, error) {
	pipeline := NewPipeline()
	return pipeline.RunPipeline(text)
}

// ProcessFile processes a text file and writes the result to an output file
func ProcessFile(inputPath, outputPath string) error {
	content, err := utils.ReadFile(inputPath)
	if err != nil {
		return err
	}
	
	result, err := ProcessText(content)
	if err != nil {
		return err
	}
	
	return utils.WriteFile(outputPath, result)
}