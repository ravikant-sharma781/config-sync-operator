BIN := bin/config-sync-operator

.PHONY: build run install sample vet tidy clean

build: vet
	go build -o $(BIN) ./cmd

run: ## Run against the current kubeconfig context (out of cluster)
	go run ./cmd

install: ## Install the CRD and RBAC into the current cluster
	kubectl apply -f config/crd/managedconfigs.yaml
	kubectl apply -f config/rbac/role.yaml

sample: ## Apply the demo ManagedConfig + target Deployment
	kubectl apply -f config/samples/sample.yaml

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
