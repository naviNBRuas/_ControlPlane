module controlplane/operator-runtime

go 1.24

replace (
	controlplane/resource-controller => ../resource-controller
	controlplane/state-reconciler => ../state-reconciler
)

require (
	controlplane/resource-controller v0.0.0
	controlplane/state-reconciler v0.0.0
)
