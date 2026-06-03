# OpenShift Deployment Tasks - Web Service API

This document outlines the tasks for containerizing and deploying a Go-based web service API to OpenShift.

## Prerequisites

- Access to an OpenShift cluster
- `oc` CLI tool installed and configured
- Docker installed locally
- Basic understanding of Docker and Kubernetes/OpenShift concepts

## Task Overview

You will:
1. Understand the application structure
2. Write a Dockerfile to containerize the Go API
3. Build and test the container locally
4. Deploy to OpenShift using one of two methods

---

## Task 1: Understand the Application

The application files are already provided in this directory:
- [`main.go`](main.go) - The main application code
- [`go.mod`](go.mod) - Go module dependencies
- [`go.sum`](go.sum) - Dependency checksums

### Examine the Code:

1. **Review [`main.go`](main.go):**
   - This is a simple REST API built with the Gin web framework
   - It manages a collection of music albums

2. **Identify the API endpoints:**
   - `GET /` - Returns "Hello"
   - `GET /albums` - Returns all albums
   - `GET /albums?maxPrice=X` - Returns albums with price ≤ X
   - `GET /albums/:id` - Returns a specific album by ID
   - `POST /albums` - Creates a new album

3. **Note important details:**
   - The application listens on port **8080**
   - Check [`go.mod`](go.mod) for the Go version requirement

### Questions to Answer:
- [ ] What port does the application listen on?
- [ ] What Go version is required (check go.mod)?
- [ ] What is the main dependency (web framework)?

---

## Task 2: Write a Dockerfile

Create a [`Dockerfile`](Dockerfile) in the root of the project that:

### Requirements:
- [ ] Uses an appropriate Go base image (consider multi-stage builds)
- [ ] Copies the application source code
- [ ] Downloads Go dependencies
- [ ] Builds the Go application
- [ ] Exposes the correct port
- [ ] Runs the application when the container starts

### Hints:
- Consider using a multi-stage build to keep the final image small
- Stage 1: Use `golang:1.x` to build the application
- Stage 2: Use a minimal image like `alpine` or `scratch` for the runtime
- Don't forget to set the working directory with `WORKDIR`
- Use `COPY` to add your source files
- Use `RUN go mod download` to fetch dependencies
- Use `RUN go build` to compile the application
- Use `EXPOSE` to document the port
- Use `CMD` or `ENTRYPOINT` to run the binary

### Example Structure:
```dockerfile
# Build stage
FROM golang:1.x AS builder
# ... your build steps

# Runtime stage
FROM alpine:latest
# ... your runtime setup
```

---

## Task 3: Build and Test Locally

### Steps:
1. Build the Docker image:
   ```bash
   docker build -t web-service-gin:latest .
   ```

2. Run the container locally:
   ```bash
   docker run -p 8080:8080 web-service-gin:latest
   ```

3. Test the API endpoints:
   ```bash
   # Test root endpoint
   curl http://localhost:8080/
   
   # Get all albums
   curl http://localhost:8080/albums
   
   # Get album by ID
   curl http://localhost:8080/albums/1
   
   # Get albums with max price
   curl 'http://localhost:8080/albums?maxPrice=40'
   
   # Create a new album
   curl -X POST http://localhost:8080/albums \
     -H "Content-Type: application/json" \
     -d '{"id":"4","title":"Kind of Blue","artist":"Miles Davis","price":49.99}'
   ```

### Checklist:
- [ ] Image builds successfully without errors
- [ ] Container starts and runs without crashing
- [ ] All API endpoints respond correctly
- [ ] No unnecessary files in the final image (check image size with `docker images`)

---

## Task 4: Deploy to OpenShift (Choose One Method)

You have two deployment options. Choose **either Option A or Option B**.

---

### Option A: Deploy Using YAML Manifests

Create Kubernetes/OpenShift YAML files to deploy your application.

#### Required Files:

You need to create three YAML files. Research the Kubernetes/OpenShift documentation to understand the structure and required fields for each:

1. **[`deployment.yaml`](deployment.yaml)** - Defines the application deployment
   - Should specify the container image you built
   - Must expose port 8080
   - Should have appropriate labels for selection
   - Consider setting replicas to 1 for this exercise

2. **[`service.yaml`](service.yaml)** - Exposes the application internally within the cluster
   - Must route traffic to your deployment using label selectors
   - Should expose port 8080 and target the container port

3. **[`route.yaml`](route.yaml)** - Exposes the application externally (OpenShift-specific)
   - Must reference your service
   - Should make the application accessible from outside the cluster

**Hints:**
- Look up the Kubernetes documentation for Deployment and Service resources
- Look up OpenShift documentation for Route resources
- Pay attention to how labels and selectors connect these resources
- Make sure port numbers match throughout (container, service, route)

#### Deployment Steps:

1. **Login to OpenShift** and create/select a project

2. **Push your Docker image** to a registry accessible by OpenShift (Docker Hub, Quay.io, or OpenShift's internal registry)

3. **Apply your YAML files** to create the deployment, service, and route

4. **Verify the deployment** - check that pods are running, service is created, and route is accessible

5. **Test the application** using the route URL

#### Checklist:
- [ ] YAML files created with correct syntax
- [ ] Image pushed to OpenShift registry
- [ ] Deployment created successfully
- [ ] Pod is running (check with `oc get pods`)
- [ ] Service is created and routing traffic
- [ ] Route is accessible from outside the cluster
- [ ] API responds correctly through the route

---

### Option B: Deploy Using `oc run` and `oc expose`

Use OpenShift CLI commands to quickly deploy your application without writing YAML files.

#### Deployment Steps:

1. **Login to OpenShift** and create/select a project

2. **Push your Docker image** to a registry accessible by OpenShift

3. **Use `oc run` or `oc create deployment`** to create a deployment from your image
   - Research the difference between `oc run` and `oc create deployment`
   - Make sure to specify the correct port (8080)

4. **Expose the deployment as a service** using `oc expose`

5. **Create a route** to make the service accessible externally

6. **Verify the deployment** - check pods, services, and routes

7. **Test the application** using the route URL

#### Checklist:
- [ ] Image available in a registry accessible by OpenShift
- [ ] Pod created and running
- [ ] Service created successfully
- [ ] Route created and accessible
- [ ] API responds correctly through the route

---

## Task 5: Verification and Testing

### Verify Your Deployment:

Use `oc` commands to check the status of your pods, services, and routes. Look up the appropriate commands to:
- View pod status and logs
- Describe services and check endpoints
- Get route information

### Test all API endpoints:
   ```bash
   # Get the route URL
   export API_URL=$(oc get route web-service-gin -o jsonpath='{.spec.host}')
   
   # Test root endpoint
   curl http://$API_URL/
   
   # Test all albums
   curl http://$API_URL/albums
   
   # Test specific album
   curl http://$API_URL/albums/1
   
   # Test max price filter
   curl http://$API_URL/albums?maxPrice=40
   
   # Test creating a new album
   curl -X POST http://$API_URL/albums \
     -H "Content-Type: application/json" \
     -d '{"id":"4","title":"Kind of Blue","artist":"Miles Davis","price":49.99}'
   ```

### Checklist:
- [ ] Pod is in "Running" state
- [ ] No errors in pod logs
- [ ] Service is routing to the correct pod
- [ ] Route is accessible from your browser
- [ ] All API endpoints return expected responses

---

## Troubleshooting

### Common Issues:

**Pod not starting:**
- Check logs: `oc logs <pod-name>`
- Check events: `oc describe pod <pod-name>`
- Verify image exists and is accessible

**Cannot access route:**
- Verify route exists: `oc get route`
- Check service is routing correctly: `oc get endpoints`
- Ensure pod is running and ready

**Image pull errors:**
- Verify image name and tag are correct
- Check registry authentication
- Ensure OpenShift can access the registry

**Application crashes:**
- Check application logs: `oc logs <pod-name>`
- Verify port configuration matches Dockerfile
- Check for missing dependencies or configuration

---

## Submission

Document your work by providing:

1. Your [`Dockerfile`](Dockerfile)
2. YAML manifests (if using Option A) or the commands used (if using Option B)
3. Screenshots or output showing:
   - Successful image build
   - Running pods (`oc get pods`)
   - Successful API response (`curl` output)
4. Any challenges faced and how you resolved them

---

## Resources

- [Gin Web Framework Documentation](https://gin-gonic.com/docs/)
- [Docker Documentation](https://docs.docker.com/)
- [OpenShift Documentation](https://docs.openshift.com/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)
- [Go Docker Best Practices](https://docs.docker.com/language/golang/)

Good luck with your deployment! 🚀