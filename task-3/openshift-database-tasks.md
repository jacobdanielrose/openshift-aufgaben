# Task 3: Connecting to PostgreSQL Database

This task builds on Task 2. You will deploy a PostgreSQL database in OpenShift and connect your application to it, replacing the in-memory storage with persistent database storage.

## Prerequisites

- Completed Task 2 (application with UI deployed to OpenShift)
- Understanding of databases and SQL
- Understanding of Kubernetes Services

## Learning Objectives

- Deploy a PostgreSQL database in OpenShift
- Use Secrets to store sensitive database credentials
- Connect applications to databases using Services
- Configure applications using environment variables
- Understand service-to-service communication in Kubernetes/OpenShift

---

## Task Overview

You will:
1. Deploy a PostgreSQL database in OpenShift
2. Create a Secret for database credentials
3. Use the provided modified application code that connects to PostgreSQL
4. Configure the application with database connection details
5. Connect the application to the database using Services
6. Test the complete system

---

## Provided Files

The following files are provided in the Task 3 directory:

- [`main.go`](main.go) - Modified application that uses PostgreSQL instead of in-memory storage
- [`index.html`](index.html) - Same web interface from Task 2
- [`go.mod`](go.mod) - Updated dependencies (includes PostgreSQL driver)
- [`go.sum`](go.sum) - Dependency checksums

**What's Changed in main.go:**
- Uses PostgreSQL database for storage instead of in-memory slice
- Reads database connection details from environment variables:
  - `DB_HOST` - Database hostname (default: localhost)
  - `DB_PORT` - Database port (default: 5432)
  - `DB_USER` - Database username (default: postgres)
  - `DB_PASSWORD` - Database password (required)
  - `DB_NAME` - Database name (default: albumdb)
- Creates the `albums` table automatically on startup
- Inserts seed data if the table is empty

---

## Part 1: Deploy PostgreSQL Database

### Step 1: Create a Secret for Database Credentials

Create a Secret to store the PostgreSQL password and other sensitive information.

**Research:**
- How to create Secrets in OpenShift
- The difference between Secrets and ConfigMaps
- How to reference Secret values in deployments

**Requirements:**
- Create a Secret named `postgres-secret`
- Include the following keys:
  - `POSTGRES_PASSWORD` - The database password
  - `POSTGRES_USER` - The database username (e.g., "albumuser")
  - `POSTGRES_DB` - The database name (e.g., "albumdb")

---

### Step 2: Create PostgreSQL Deployment

Create a deployment for PostgreSQL.

**Research:**
- Official PostgreSQL Docker images
- PostgreSQL environment variables
- How to use Secrets as environment variables in deployments

**Requirements:**
- Use the official PostgreSQL image (e.g., `postgres:15-alpine`)
- Set environment variables from the Secret you created
- The deployment should be named `postgres`
- Consider adding a label like `app: postgres` for service selection

**Hints:**
- PostgreSQL listens on port 5432 by default
- You'll need to reference the Secret in the deployment's environment variables
- Look up `envFrom` or `env` with `secretKeyRef` in Kubernetes documentation

---

### Step 3: Create PostgreSQL Service

Create a Service to expose PostgreSQL within the cluster.

**Research:**
- Kubernetes Service types (ClusterIP, NodePort, LoadBalancer)
- How Services use selectors to find Pods
- Service DNS names in Kubernetes

**Requirements:**
- Create a Service named `postgres`
- Type should be `ClusterIP` (internal only, not exposed externally)
- Expose port 5432
- Use selectors to match your PostgreSQL deployment

**Important:**
- The Service name `postgres` will be the hostname your application uses to connect
- Services create DNS entries in the format: `<service-name>.<namespace>.svc.cluster.local`
- Within the same namespace, you can use just the service name (e.g., `postgres`)

---

## Part 2: Update Application Deployment

### Step 4: Rebuild Application Image

Build a new Docker image with the updated code that includes PostgreSQL support:

1. Use the provided [`main.go`](main.go) which includes database connectivity
2. Build your Docker image with a new tag (e.g., `v3` or `with-db`)
3. Push the new image to your registry

---

### Step 5: Update Application Deployment

Modify your application deployment to connect to the PostgreSQL database.

**Requirements:**
- Use the new Docker image (v3/with-db)
- Add environment variables for database connection:
  - `DB_HOST` - Should point to the PostgreSQL Service name (e.g., `postgres`)
  - `DB_PORT` - Should be `5432`
  - `DB_USER` - Should reference the Secret
  - `DB_PASSWORD` - Should reference the Secret
  - `DB_NAME` - Should reference the Secret
- Keep the ConfigMap mount for the HTML file from Task 2

**Hints:**
- You can reference Secret values using `secretKeyRef` in environment variables
- The `DB_HOST` should be the name of your PostgreSQL Service
- Make sure both deployments are in the same namespace

**Example environment variable structure (research the exact syntax):**
```yaml
env:
  - name: DB_HOST
    value: postgres
  - name: DB_PASSWORD
    valueFrom:
      secretKeyRef:
        name: postgres-secret
        key: POSTGRES_PASSWORD
```

---

## Part 3: Deploy and Test

### Step 6: Deploy Everything

Deploy all components in the correct order:

1. Create the Secret
2. Deploy PostgreSQL (deployment + service)
3. Wait for PostgreSQL to be ready
4. Deploy/update your application
5. Verify both pods are running

---

### Step 7: Verify Database Connection

Check that your application successfully connected to the database:

**Verification steps:**
- Check application pod logs for "Successfully connected to database!" message
- Verify no connection errors in the logs
- Check that the `albums` table was created
- Verify seed data was inserted

**Useful commands to research:**
- How to view pod logs
- How to execute commands inside a pod
- How to connect to PostgreSQL from within a pod

---

### Step 8: Test the Application

Test the complete system through the web interface and API:

**Test the UI:**
1. Access your application through the OpenShift route
2. Verify the three seed albums are displayed
3. Add a new album through the form
4. Verify it appears in the list
5. Refresh the page - the album should still be there (persisted in database)

**Test the API:**
```bash
# Get the route URL
export API_URL=$(oc get route web-service-gin -o jsonpath='{.spec.host}')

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

---

## Verification Checklist

- [ ] Secret created with database credentials
- [ ] PostgreSQL deployment created and running
- [ ] PostgreSQL Service created (ClusterIP)
- [ ] Application rebuilt with new database code
- [ ] Application deployment updated with database environment variables
- [ ] Application pod successfully connects to database
- [ ] Database table created automatically
- [ ] Seed data inserted into database
- [ ] Web interface displays albums from database
- [ ] New albums can be added and persist after page refresh
- [ ] All API endpoints work correctly
- [ ] Data persists even if application pod restarts

---

## Troubleshooting

### Application can't connect to database:
- Verify PostgreSQL pod is running: check pod status
- Check PostgreSQL Service exists and has endpoints
- Verify environment variables in application deployment
- Check application logs for connection errors
- Verify Secret exists and contains correct values
- Ensure both pods are in the same namespace

### Database connection refused:
- Check if PostgreSQL is ready (may take a few seconds to start)
- Verify the Service name matches the `DB_HOST` value
- Check that port 5432 is correctly configured
- Verify PostgreSQL pod logs for startup errors

### Application starts but no data:
- Check application logs for database errors
- Verify database credentials are correct
- Check if table was created successfully
- Try connecting to PostgreSQL directly to inspect the database

### Data not persisting:
- Verify you're actually using the database version of the code
- Check application logs for database write errors
- Verify the database pod hasn't restarted (which would lose data without persistent storage)

### How to inspect the database:
Research how to:
- Execute a shell in the PostgreSQL pod
- Connect to PostgreSQL using `psql`
- List tables and query data
- Example: `psql -U <username> -d <database> -c "SELECT * FROM albums;"`

---

## Understanding Service Communication

**How Services Work:**
- Services provide stable DNS names for pods
- Pods can communicate using service names as hostnames
- Services route traffic to pods based on label selectors
- ClusterIP services are only accessible within the cluster

**In this task:**
- Your application connects to `postgres` (the Service name)
- Kubernetes DNS resolves `postgres` to the Service's ClusterIP
- The Service routes traffic to the PostgreSQL pod
- This works because both are in the same namespace

---

## Submission

Document your work by providing:

1. Secret YAML or command used to create it
2. PostgreSQL Deployment YAML
3. PostgreSQL Service YAML
4. Updated application Deployment YAML
5. Screenshots showing:
   - Both pods running
   - Application logs showing successful database connection
   - Web interface with albums from database
   - Adding a new album and it persisting after refresh
   - API response showing albums from database

---

## Resources

- [Kubernetes Secrets Documentation](https://kubernetes.io/docs/concepts/configuration/secret/)
- [Kubernetes Services Documentation](https://kubernetes.io/docs/concepts/services-networking/service/)
- [PostgreSQL Docker Image](https://hub.docker.com/_/postgres)
- [PostgreSQL Environment Variables](https://www.postgresql.org/docs/current/libpq-envars.html)
- [Go PostgreSQL Driver (pq)](https://github.com/lib/pq)

Good luck! 🚀