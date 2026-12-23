// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package http

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	stdhttp "net/http"
	"time"

	"golang.org/x/time/rate"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func respondRequestEntityTooLarge(w stdhttp.ResponseWriter, r *stdhttp.Request, message string) {
	respondMiddlewareError(w, r, domain.ErrCodeRequestTooLarge, message)
}

func respondRequestBodyTooLarge(w stdhttp.ResponseWriter, r *stdhttp.Request, maxBytes int64) {
	respondRequestEntityTooLarge(w, r, requestBodyTooLargeMessage(maxBytes))
}

func respondUploadBodyTooLarge(
	w stdhttp.ResponseWriter,
	r *stdhttp.Request,
	contentLength, maxFileSize int64,
) {
	respondRequestEntityTooLarge(w, r, uploadBodyTooLargeMessage(contentLength, maxFileSize))
}

// respondRateLimitExceeded answers 429 with the seconds until the caller's
// next request passes.
func respondRateLimitExceeded(w stdhttp.ResponseWriter, r *stdhttp.Request, wait time.Duration) {
	seconds := max(1, int(math.Ceil(wait.Seconds())))
	setRetryAfter(w, seconds)
	respondMiddlewareError(w, r, domain.ErrCodeRateLimited, fmt.Sprintf(rateLimitExceededFormat, seconds))
}

// takeToken takes one request from limiter, or returns how long until it has one.
func takeToken(limiter *rate.Limiter) (time.Duration, bool) {
	reservation := limiter.Reserve()
	if !reservation.OK() {
		return time.Minute, false
	}
	wait := reservation.Delay()
	if wait > 0 {
		reservation.Cancel()
		return wait, false
	}
	return 0, true
}

func RateLimitMiddleware(
	requestsPerMinute, burst int,
	trustedProxies []string,
) func(stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	debugEnter("RateLimitMiddleware")
	return rateLimitBy(requestsPerMinute, burst, func(r *stdhttp.Request) string {
		return extractClientIP(r, trustedProxies)
	})
}

// rateLimitBy limits the requests that share a key.
func rateLimitBy(
	requestsPerMinute, burst int,
	key func(*stdhttp.Request) string,
) func(stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	store := newIPLimiterStore(requestsPerMinute, burst)
	return func(next stdhttp.HandlerFunc) stdhttp.HandlerFunc {
		return func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if wait, ok := takeToken(store.get(key(r))); !ok {
				respondRateLimitExceeded(w, r, wait)
				return
			}
			next(w, r)
		}
	}
}

// BodyLimitMiddleware answers 413 for a body over maxBytes, before the
// workflow runs. A body with no declared length is read here to measure it.
func BodyLimitMiddleware(maxBytes int64) func(stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	debugEnter("BodyLimitMiddleware")
	return func(next stdhttp.HandlerFunc) stdhttp.HandlerFunc {
		return func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if shouldSkipBodyLimit(r) {
				next(w, r)
				return
			}

			if exceedsMaxSize(r.ContentLength, maxBytes) {
				respondRequestBodyTooLarge(w, r, maxBytes)
				return
			}
			if r.Body != nil && r.ContentLength < 0 {
				body, err := io.ReadAll(wrapMaxBytesReader(w, r.Body, maxBytes))
				var tooLarge *stdhttp.MaxBytesError
				if errors.As(err, &tooLarge) {
					respondRequestBodyTooLarge(w, r, maxBytes)
					return
				}
				if err != nil {
					respondMiddlewareError(w, r, domain.ErrCodeBadRequest, "cannot read the request body: "+err.Error())
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
			}
			next(w, r)
		}
	}
}

func ConcurrentLimitMiddleware(limit int) func(stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	debugEnter("ConcurrentLimitMiddleware")
	sem := make(chan struct{}, limit)
	return func(next stdhttp.HandlerFunc) stdhttp.HandlerFunc {
		return func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
				next(w, r)
			default:
				setRetryAfter(w, capacityRetryAfterSeconds)
				respondMiddlewareError(
					w,
					r,
					domain.ErrCodeServiceUnavail,
					serverAtCapacityMessage,
				)
			}
		}
	}
}

func UploadMiddleware(maxFileSize int64) func(stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	debugEnter("UploadMiddleware")
	return func(next stdhttp.HandlerFunc) stdhttp.HandlerFunc {
		return func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if !isMultipartContentType(requestContentType(r)) {
				next(w, r)
				return
			}

			if exceedsMaxSize(r.ContentLength, maxFileSize) {
				respondUploadBodyTooLarge(w, r, r.ContentLength, maxFileSize)
				return
			}

			r.Body = wrapMaxBytesReader(w, r.Body, maxFileSize)
			next(w, r)
		}
	}
}
