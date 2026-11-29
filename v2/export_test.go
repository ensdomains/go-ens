// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package v2

import "time"

// SetCommitmentPollingForTest shortens the commitment-visibility polling and
// returns a function that restores it.
func SetCommitmentPollingForTest(interval, visibility time.Duration) func() {
	pi, vt := commitmentPollInterval, commitmentVisibilityTimeout
	commitmentPollInterval, commitmentVisibilityTimeout = interval, visibility
	return func() { commitmentPollInterval, commitmentVisibilityTimeout = pi, vt }
}

// SetPaymentPollingForTest shortens the payment-visibility polling and
// returns a function that restores it.
func SetPaymentPollingForTest(interval time.Duration, retries int) func() {
	pi, pr := paymentPollInterval, paymentVisibilityRetries
	paymentPollInterval, paymentVisibilityRetries = interval, retries
	return func() { paymentPollInterval, paymentVisibilityRetries = pi, pr }
}
