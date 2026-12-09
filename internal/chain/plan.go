// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package chain

// StepKind names what one transaction of a Plan does.
type StepKind string

// Step kinds.
const (
	StepApprove        StepKind = "approve"
	StepRenew          StepKind = "renew"
	StepDeployRegistry StepKind = "deployUserRegistry"
	StepSetSubregistry StepKind = "setSubregistry"
	StepSetParent      StepKind = "setParent"
	StepRegister       StepKind = "register"
	StepSetResolver    StepKind = "setResolver"
	StepClaimReverse   StepKind = "claimReverse"
	StepSetName        StepKind = "setName"
	StepTransfer       StepKind = "transfer"
	StepSetManager     StepKind = "setManager"
)

// Step is one transaction of a Plan.
type Step struct {
	Kind StepKind
	Call Call
}

// Plan is an ordered list of transactions that together make one change.
// Each step must be mined before the next is sent: later steps can depend on
// state the earlier ones write.
type Plan struct {
	Steps []Step
}

// Add appends a step.
func (p *Plan) Add(kind StepKind, call Call) {
	p.Steps = append(p.Steps, Step{Kind: kind, Call: call})
}
