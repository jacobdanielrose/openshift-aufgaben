# Task 2: Serving Static HTML with ConfigMaps

This task builds on Task 1. You will use an OpenShift ConfigMap to store and inject HTML content into your deployment, allowing the application to serve a web interface.

## Prerequisites

- Completed Task 1 (application deployed to OpenShift)
- Understanding of ConfigMaps in Kubernetes/OpenShift

## Learning Objectives

- Understand how ConfigMaps work in OpenShift
- Learn to mount ConfigMaps as files in containers
- Update deployments to use ConfigMaps
- Serve static content from Go applications

---

## Task Overview

You will:
1. Use the provided modified Go application and HTML interface
2. Create a ConfigMap containing the HTML content
3. Update your deployment to mount the ConfigMap
4. Rebuild, redeploy, and test the application

---

## Provided Files

The following files are provided in the Task 2 directory:

- [`main.go`](main.go) - Modified Go application that serves static HTML from `/static/index.html`
- [`index.html`](index.html) - Web interface with a form to add albums and display the album list
- [`go.mod`](go.mod) - Go module dependencies
- [`go.sum`](go.sum) - Dependency checksums

**What's Changed in main.go:**
- The root route `/` now serves the HTML file from `/static/index.html`
- All API endpoints remain the same as Task 1

**What's in index.html:**
- A form to add new albums (ID, Title, Artist, Price)
- A display area showing all albums
- JavaScript that uses `fetch()` to interact with the API

---

## Part 1: Build the New Docker Image

### Step 1: Rebuild Your Docker Image

Use the same Dockerfile from Task 1 to build a new image with the updated code:

1. Build your Docker image with a new tag (e.g., `v2` or `with-ui`)
2. Push the new image to your registry
3. Note the new image tag for use in your deployment

**Note:** The Dockerfile doesn't need to change - it will build the new `main.go` automatically.

---

## Part 2: Create and Use ConfigMap

### Step 2: Create a ConfigMap

Create a ConfigMap in OpenShift that contains your `index.html` file.

**Research:**
- How to create a ConfigMap from a file using `oc create configmap`
- How to define a ConfigMap in YAML format
- The difference between `data` and `binaryData` in ConfigMaps

**Requirements:**
- Name the ConfigMap appropriately (e.g., `web-service-ui`)
- Store the `index.html` content in the ConfigMap
- The ConfigMap should be in the same namespace as your deployment

---

## Part 4: Update Your Deployment

### Step 3: Mount the ConfigMap in Your Deployment

Update your deployment YAML (or create a new one) to:

**Requirements:**
1. Use the new Docker image (v2/with-ui)
2. Mount the ConfigMap as a volume
3. Mount the volume to `/static` directory in the container
4. Ensure the file is accessible at `/static/index.html`

**Research:**
- How to define volumes in a Deployment
- How to use `configMap` as a volume source
- How to use `volumeMounts` in container specs
- The `items` field to map ConfigMap keys to file paths

**Hints:**
- You'll need to add a `volumes` section to your pod spec
- You'll need to add a `volumeMounts` section to your container spec
- The ConfigMap key should match the filename you want

---

## Part 5: Deploy and Test

### Step 4: Apply Changes

1. Apply your updated deployment
2. If you created a new deployment, delete the old one first
3. Verify the pod starts successfully
4. Check that the ConfigMap is mounted correctly

### Step 5: Test the Application

**Test the UI:**
1. Access your application through the OpenShift route
2. Navigate to the root path or `/ui` (depending on your implementation)
3. Verify the HTML page loads correctly
4. Test adding a new album through the form
5. Verify the album appears in the list
6. Verify the album was actually created (check via API endpoint)

**Test the API:**
Ensure all original API endpoints still work:
```bash
# Get the route URL
export API_URL=$(oc get route web-service-gin -o jsonpath='{.spec.host}')

# Test API endpoints
curl http://$API_URL/albums
curl http://$API_URL/albums/1
```

---

## Verification Checklist

- [ ] Modified Go application serves static HTML
- [ ] Rebuilt and pushed new Docker image
- [ ] Created `index.html` with form and album list
- [ ] Created ConfigMap containing the HTML file
- [ ] Updated deployment to mount ConfigMap
- [ ] Pod is running with new image
- [ ] ConfigMap is correctly mounted at `/static/index.html`
- [ ] HTML page is accessible through the browser
- [ ] Form successfully adds new albums
- [ ] Album list displays correctly
- [ ] API endpoints still work as expected

---

## Troubleshooting

### HTML page not loading:
- Check if the route is correctly pointing to your service
- Verify the Go application is serving the file at the correct path
- Check pod logs for any errors
- Verify the ConfigMap is mounted: `oc exec <pod-name> -- ls -la /static`

### ConfigMap not updating:
- ConfigMaps are not automatically reloaded in running pods
- You need to restart the pod or delete it to pick up ConfigMap changes
- Consider using `oc rollout restart deployment/<deployment-name>`

### Form not submitting:
- Check browser console for JavaScript errors
- Verify the API endpoint URLs are correct
- Check CORS settings if needed (Gin handles this by default)
- Verify the request format matches what the API expects

### File not found in container:
- Verify ConfigMap exists: `oc get configmap`
- Check ConfigMap content: `oc describe configmap <configmap-name>`
- Verify volume mount in deployment: `oc describe deployment <deployment-name>`
- Check if file exists in pod: `oc exec <pod-name> -- cat /static/index.html`

---

## Submission

Document your work by providing:

1. Modified [`main.go`](main.go) file
2. Your [`index.html`](index.html) file
3. ConfigMap YAML or the command used to create it
4. Updated deployment YAML
5. Screenshots showing:
   - The HTML page in a browser
   - Successfully adding an album through the form
   - The album appearing in the list
   - API response confirming the album was created

---

## Resources

- [Kubernetes ConfigMaps Documentation](https://kubernetes.io/docs/concepts/configuration/configmap/)
- [OpenShift ConfigMaps Documentation](https://docs.openshift.com/container-platform/latest/nodes/pods/nodes-pods-configmaps.html)
- [Gin Static Files Documentation](https://gin-gonic.com/docs/examples/serving-static-files/)
- [JavaScript Fetch API](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API)

Good luck! 🚀