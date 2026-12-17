/*******************************************************************************
 * @file
 * @brief Tests asynchronous function execution and result extraction.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: LicenseRef-MSLA
 *
 * The licensor of this software is Silicon Laboratories Inc. Your use of this
 * software is governed by the terms of the Silicon Labs Master Software License
 * Agreement (MSLA) available at
 * www.silabs.com/about-us/legal/master-software-license-agreement
 * By installing, copying or otherwise using this software, you agree to the
 * terms of the MSLA.
 *
 ******************************************************************************/

//Package util implementation
package util

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test helper functions
func successFunction() (string, error) {
	return "success", nil
}

func errorFunction() (string, error) {
	return "", errors.New("test error")
}

func panicFunction() (string, error) {
	panic("test panic")
}

func contextAwareFunction(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(50 * time.Millisecond):
		return "context result", nil
	}
}

func contextSlowFunction(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(200 * time.Millisecond):
		return "slow context result", nil
	}
}

// Test ExtractAsyncData function
func TestExtractAsyncData(t *testing.T) {
	t.Run("successful extraction", func(t *testing.T) {
		result := AsyncResult{Data: "test data", Error: nil}

		data, err := ExtractAsyncData[string](result, "test context")

		assert.NoError(t, err)
		assert.Equal(t, "test data", data)
	})

	t.Run("error in result", func(t *testing.T) {
		testErr := errors.New("test error")
		result := AsyncResult{Data: nil, Error: testErr}

		data, err := ExtractAsyncData[string](result, "test context")

		assert.Error(t, err)
		assert.Equal(t, testErr, err)
		assert.Equal(t, "", data) // Zero value for string
	})

	t.Run("type mismatch", func(t *testing.T) {
		result := AsyncResult{Data: 123, Error: nil} // int instead of string

		data, err := ExtractAsyncData[string](result, "test context")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unexpected type for test context result")
		assert.Equal(t, "", data) // Zero value for string
	})

	t.Run("nil data with no error", func(t *testing.T) {
		result := AsyncResult{Data: nil, Error: nil}

		data, err := ExtractAsyncData[string](result, "test context")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unexpected type")
		assert.Equal(t, "", data)
	})
}

// Test RunAsync function
func TestRunAsync(t *testing.T) {
	t.Run("successful execution", func(t *testing.T) {
		resultChan := RunAsync(successFunction)

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "success test")
			assert.NoError(t, err)
			assert.Equal(t, "success", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("error execution", func(t *testing.T) {
		resultChan := RunAsync(errorFunction)

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "error test")
			assert.Error(t, err)
			assert.Equal(t, "test error", err.Error())
			assert.Equal(t, "", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("panic recovery", func(t *testing.T) {
		resultChan := RunAsync(panicFunction)

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "panic test")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "panic in async operation")
			assert.Contains(t, err.Error(), "test panic")
			assert.Equal(t, "", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("closure with arguments", func(t *testing.T) {
		arg1 := "hello"
		arg2 := 42

		resultChan := RunAsync(func() (string, error) {
			return fmt.Sprintf("%s %d", arg1, arg2), nil
		})

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "closure test")
			assert.NoError(t, err)
			assert.Equal(t, "hello 42", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("multiple concurrent executions", func(t *testing.T) {
		numRoutines := 5
		channels := make([]<-chan AsyncResult, numRoutines)

		// Start multiple async operations
		for i := 0; i < numRoutines; i++ {
			idx := i
			channels[i] = RunAsync(func() (int, error) {
				time.Sleep(10 * time.Millisecond) // Small delay
				return idx, nil
			})
		}

		// Collect results
		results := make([]int, numRoutines)
		for i, ch := range channels {
			select {
			case result := <-ch:
				data, err := ExtractAsyncData[int](result, fmt.Sprintf("concurrent test %d", i))
				require.NoError(t, err)
				results[i] = data
			case <-time.After(1 * time.Second):
				t.Fatalf("timeout waiting for result %d", i)
			}
		}

		// Verify all results
		for i := 0; i < numRoutines; i++ {
			assert.Equal(t, i, results[i])
		}
	})

	t.Run("channel closes after completion", func(t *testing.T) {
		resultChan := RunAsync(successFunction)

		// First read should get the result
		result, ok := <-resultChan
		assert.True(t, ok)
		assert.NotNil(t, result)

		// Second read should indicate closed channel
		_, ok = <-resultChan
		assert.False(t, ok, "channel should be closed after first read")
	})
}

// Test RunAsyncWithContext function
func TestRunAsyncWithContext(t *testing.T) {
	t.Run("successful execution with context", func(t *testing.T) {
		ctx := context.Background()
		resultChan := RunAsyncWithContext(ctx, contextAwareFunction)

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "context success test")
			assert.NoError(t, err)
			assert.Equal(t, "context result", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("context cancellation before execution", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		resultChan := RunAsyncWithContext(ctx, contextAwareFunction)

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "context cancel test")
			assert.Error(t, err)
			assert.Equal(t, context.Canceled, err)
			assert.Equal(t, "", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("context cancellation during execution", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		resultChan := RunAsyncWithContext(ctx, contextSlowFunction)

		// Cancel after a short delay
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "context cancel during test")
			assert.Error(t, err)
			assert.Equal(t, context.Canceled, err)
			assert.Equal(t, "", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("context timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		resultChan := RunAsyncWithContext(ctx, contextSlowFunction)

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "context timeout test")
			assert.Error(t, err)
			assert.Equal(t, context.DeadlineExceeded, err)
			assert.Equal(t, "", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("panic recovery with context", func(t *testing.T) {
		ctx := context.Background()

		resultChan := RunAsyncWithContext(ctx, func(ctx context.Context) (string, error) {
			panic("context panic test")
		})

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "context panic test")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "panic in async operation")
			assert.Contains(t, err.Error(), "context panic test")
			assert.Equal(t, "", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("closure with context and arguments", func(t *testing.T) {
		ctx := context.Background()
		arg1 := "context"
		arg2 := "test"

		resultChan := RunAsyncWithContext(ctx, func(ctx context.Context) (string, error) {
			// Simulate checking context while processing
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			default:
				return fmt.Sprintf("%s %s", arg1, arg2), nil
			}
		})

		select {
		case result := <-resultChan:
			data, err := ExtractAsyncData[string](result, "context closure test")
			assert.NoError(t, err)
			assert.Equal(t, "context test", data)
		case <-time.After(1 * time.Second):
			t.Fatal("timeout waiting for result")
		}
	})

	t.Run("channel closes after completion with context", func(t *testing.T) {
		ctx := context.Background()
		resultChan := RunAsyncWithContext(ctx, contextAwareFunction)

		// First read should get the result
		result, ok := <-resultChan
		assert.True(t, ok)
		assert.NotNil(t, result)

		// Second read should indicate closed channel
		_, ok = <-resultChan
		assert.False(t, ok, "channel should be closed after first read")
	})
}

// Benchmark tests
func BenchmarkRunAsync(b *testing.B) {
	for i := 0; i < b.N; i++ {
		resultChan := RunAsync(successFunction)
		<-resultChan
	}
}

func BenchmarkRunAsyncWithContext(b *testing.B) {
	ctx := context.Background()
	for i := 0; i < b.N; i++ {
		resultChan := RunAsyncWithContext(ctx, contextAwareFunction)
		<-resultChan
	}
}

func BenchmarkExtractAsyncData(b *testing.B) {
	result := AsyncResult{Data: "benchmark test", Error: nil}

	for i := 0; i < b.N; i++ {
		_, _ = ExtractAsyncData[string](result, "benchmark")
	}
}

func TestRunAsyncWhenIsTestTrue(t *testing.T) {
	resultChan := RunAsync(successFunction, true)

	result := <-resultChan
	data, err := ExtractAsyncData[string](result, "isTest true")
	require.NoError(t, err)
	assert.Equal(t, "success", data)

	_, ok := <-resultChan
	assert.False(t, ok, "channel should be closed after sync run")
}

func TestRunAsyncWithContextWhenIsTestTrue(t *testing.T) {
	ctx := context.Background()
	resultChan := RunAsyncWithContext(ctx, func(ctx context.Context) (string, error) {
		return "sync-with-context", nil
	}, true)

	result := <-resultChan
	data, err := ExtractAsyncData[string](result, "isTest true with context")
	require.NoError(t, err)
	assert.Equal(t, "sync-with-context", data)

	_, ok := <-resultChan
	assert.False(t, ok, "channel should be closed after sync run")
}
