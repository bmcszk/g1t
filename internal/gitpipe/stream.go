// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe

import (
	"context"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// streamLines hands every standard-output line of cmd to consume while standard error is drained, because t2_1's
// Stream refuses to finish until both channels are read.
func streamLines(ctx context.Context, cmd *git.Command, consume func(string) error) error {
	stream, err := cmd.Stream(ctx)
	if err != nil {
		return err
	}

	return drainLines(stream, consume)
}

// streamRawLines is streamLines with each line handed over exactly as git wrote it, carriage returns included: patch
// bytes carry the line terminator's CR as content, so a stripped patch would not apply to a CRLF file.
func streamRawLines(ctx context.Context, cmd *git.Command, consume func(string) error) error {
	stream, err := cmd.StreamRaw(ctx)
	if err != nil {
		return err
	}

	return drainLines(stream, consume)
}

func drainLines(stream *git.Stream, consume func(string) error) error {
	var stderr []string
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		for line := range stream.Errors() {
			stderr = append(stderr, line)
		}
	}()

	var consumeErr error
	for line := range stream.Lines() {
		if consumeErr == nil {
			consumeErr = consume(line)
		}
	}
	<-drained

	if waitErr := stream.Wait(); waitErr != nil {
		if len(stderr) == 0 {
			return waitErr
		}

		return fmt.Errorf("%w: %s", waitErr, strings.Join(stderr, "\n"))
	}

	return consumeErr
}
