# example-go-service

A simple Go HTTP service that returns the pod hostname, demonstrating Kubernetes round-robin load balancing across replicas.

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/)
- [minikube](https://minikube.sigs.k8s.io/docs/start/)
- [kubectl](https://kubernetes.io/docs/tasks/tools/)

## Running Locally

### 1. Start minikube

```bash
minikube start
```

### 2. Build and push the Docker image

```bash
docker build -t ehollmon/example-go-service:0.1 .
docker push ehollmon/example-go-service:0.1
```

### 3. Apply the Kubernetes manifests

```bash
kubectl apply -f k8s/example-go-deployment.yaml
kubectl apply -f k8s/example-go-service.yaml
```

### 4. Verify pods are running

```bash
kubectl get pods
```

All 3 pods should show `Running` before proceeding.

### 5. Access the service

On macOS, the minikube IP is not directly reachable from the host. Use the minikube tunnel instead:

```bash
minikube service example-go-service --url
```

This prints a `localhost` URL you can curl or open in a browser.

```bash
curl $(minikube service example-go-service --url)
```

### 6. Observe round-robin load balancing

Run the curl command several times and you should see different pod hostnames in the response, confirming traffic is distributed across all 3 replicas.

## Teardown

```bash
kubectl delete -f k8s/
minikube stop
```
