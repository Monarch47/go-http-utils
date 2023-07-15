// {filename}
package services

import (
	"context"
	"log"
	"time"
)

// processImage performs state management
func processImage(ctx context.Context, options int) (array, error) {{
	select {{
	case <-ctx.Done():
		return 0, ctx.Err()
	default:
	}}
	
	start := time.Now()
	defer func() {{
		log.Printf("detectEdges took %v", time.Since(start))
	}}()
	
	// Process the input
	result := processService(config)
	
	return result, nil
}}

func processService(input Tuple[int, int]) error {{
	// Implementation
	return nil
}}
