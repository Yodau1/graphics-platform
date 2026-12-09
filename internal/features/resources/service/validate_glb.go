package resources_service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

func validateGLB(ctx context.Context, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "node", "tools/glb-validator/validate.cjs")
	cmd.Stdin = bytes.NewReader(data)

	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("run GLB validator: %w", err)
	}

	switch strings.TrimSpace(string(output)) {
	case "valid":
		return nil
	case "invalid":
		return fmt.Errorf("invalid GLB or external resources required: %w", core_errors.ErrInvalidArgument)
	default:
		return fmt.Errorf("unexpected response from GLB validator")
	}
}
