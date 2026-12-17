/*******************************************************************************
 * @file
 * @brief Asynchronous function execution and result extraction.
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
	"fmt"
)

type AsyncResult struct {
	Data  any
	Error error
}

// ExtractAsyncData extracts typed data from asyncResult with proper error handling
func ExtractAsyncData[T any](result AsyncResult, context string) (T, error) {
	var zero T // Zero value of type T

	if result.Error != nil {
		return zero, result.Error
	}

	typedData, ok := result.Data.(T)
	if !ok {
		return zero, fmt.Errorf("unexpected type for %s result: expected %T, got %T",
			context, zero, result.Data)
	}

	return typedData, nil
}

// RunAsync executes a function asynchronously and returns a channel with asyncResult
// Includes panic recovery and simplified error handling
// Use closures to pass arguments to functions that need them
//
// Examples:
//
//	// No arguments
//	resultChan := runAsync(someFunction)
//
//	// With arguments (using closure)
//	resultChan := runAsync(func() (ReturnType, error) {
//	    return someFunction(arg1, arg2, arg3)
//	})
//
//	// Method calls with receiver
//	resultChan := runAsync(func() (ReturnType, error) {
//	    return obj.Method(arg1, arg2)
//	})
//
// Optional isTest: when the first value is true, fn runs synchronously on the caller goroutine
// (same channel + panic behavior as the async path). Omitted or false keeps the default async behavior.
// Go has no default arguments; the variadic form makes the “default false” call site simply RunAsync(fn).
func RunAsync[T any](fn func() (T, error), isTest ...bool) <-chan AsyncResult {
	sync := len(isTest) > 0 && isTest[0]
	result := make(chan AsyncResult, 1)

	run := func() {
		defer close(result)

		defer func() {
			if r := recover(); r != nil {
				result <- AsyncResult{Error: fmt.Errorf("panic in async operation: %v", r)}
			}
		}()

		data, err := fn()
		result <- AsyncResult{Data: data, Error: err}
	}

	if sync {
		run()
		return result
	}
	go run()
	return result
}

// RunAsyncWithContext executes a function asynchronously with context support
// Includes panic recovery, cancellation support, and simplified error handling
// Use closures to pass arguments to functions that need them
//
// Examples:
//
//	// No arguments with timeout context
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	resultChan := runAsyncWithContext(ctx, someFunction)
//
//	// With arguments using closure and cancellation context
//	ctx, cancel := context.WithCancel(context.Background())
//	defer cancel()
//	resultChan := runAsyncWithContext(ctx, func(ctx context.Context) (ReturnType, error) {
//	    return someFunction(ctx, arg1, arg2, arg3)
//	})
//
//	// Method calls with receiver and context
//	ctx := context.Background()
//	resultChan := runAsyncWithContext(ctx, func(ctx context.Context) (ReturnType, error) {
//	    return obj.MethodWithContext(ctx, arg1, arg2)
//	})
//
//	// Handling cancellation
//	ctx, cancel := context.WithCancel(context.Background())
//	resultChan := runAsyncWithContext(ctx, func(ctx context.Context) (string, error) {
//	    select {
//	    case <-ctx.Done():
//	        return "", ctx.Err()
//	    default:
//	        return longRunningOperation(ctx)
//	    }
//	})
//	// Cancel if needed: cancel()
//
// Optional isTest: same contract as RunAsync.
func RunAsyncWithContext[T any](ctx context.Context, fn func(context.Context) (T, error), isTest ...bool) <-chan AsyncResult {
	sync := len(isTest) > 0 && isTest[0]
	result := make(chan AsyncResult, 1)

	run := func() {
		defer close(result)

		defer func() {
			if r := recover(); r != nil {
				result <- AsyncResult{Error: fmt.Errorf("panic in async operation: %v", r)}
			}
		}()

		select {
		case <-ctx.Done():
			result <- AsyncResult{Error: ctx.Err()}
			return
		default:
		}

		data, err := fn(ctx)
		result <- AsyncResult{Data: data, Error: err}
	}

	if sync {
		run()
		return result
	}
	go run()
	return result
}
