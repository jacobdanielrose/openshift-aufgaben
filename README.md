# OpenShift Learning Tasks

This repository contains three progressive tasks for learning OpenShift deployment concepts using a Go-based web service API.

## 📚 Task Overview

### task-1: Basic Deployment
Learn to containerize and deploy a simple Go REST API to OpenShift.

**Topics Covered:**
- Docker multi-stage builds
- OpenShift Deployments
- Services and Routes
- Basic container orchestration

**Files:** [`task-1/`](task-1/)

---

### task-2: ConfigMaps
Extend the application to serve static HTML content using ConfigMaps.

**Topics Covered:**
- ConfigMaps for configuration management
- Volume mounts
- Serving static content
- Separating configuration from code

**Files:** [`task-2/`](task-2/)

---

### task-3: Database Integration
Connect the application to a PostgreSQL database using Secrets and Services.

**Topics Covered:**
- Secrets for sensitive data
- Service-to-service communication
- Database deployments
- Environment variable injection
- Multi-container applications

**Files:** [`task-3/`](task-3/)

---

## 🎯 Learning Path

Complete the tasks in order:
1. **task-1** → Basic deployment skills
2. **task-2** → Configuration management
3. **task-3** → Database integration and service discovery

Each task builds on the previous one, introducing new OpenShift concepts progressively.

---

## 📁 Repository Structure

```
openshift-aufgaben/
├── .gitignore                    # Excludes solution folders
├── README.md                     # This file
│
├── task-1/                       # Basic Deployment
│   ├── main.go                   # Go REST API
│   ├── go.mod                    # Dependencies
│   ├── go.sum                    # Checksums
│   ├── openshift-deployment-tasks.md  # Instructions
│   └── solution/                 # ⚠️ Solutions (gitignored)
│       ├── Dockerfile
│       ├── deployment.yaml
│       └── README.md
│
├── task-2/                       # ConfigMaps
│   ├── main.go                   # API with static file serving
│   ├── index.html                # Web UI
│   ├── go.mod
│   ├── go.sum
│   ├── openshift-configmap-tasks.md  # Instructions
│   └── solution/                 # ⚠️ Solutions (gitignored)
│       ├── Dockerfile
│       ├── configmap.yaml
│       ├── deployment.yaml
│       └── README.md
│
└── task-3/                       # Database Integration
    ├── main.go                   # API with PostgreSQL
    ├── index.html                # Web UI
    ├── go.mod
    ├── go.sum
    ├── openshift-database-tasks.md  # Instructions
    └── solution/                 # ⚠️ Solutions (gitignored)
        ├── Dockerfile
        ├── postgres-secret.yaml
        ├── postgres-deployment.yaml
        ├── app-deployment.yaml
        ├── configmap.yaml
        ├── deploy-all.sh
        └── README.md
```

---

## 🚀 Getting Started

### Prerequisites

- Access to an OpenShift cluster
- `oc` CLI tool installed and configured
- Docker installed locally
- Basic understanding of:
  - Docker containers
  - Kubernetes/OpenShift concepts
  - Go programming (helpful but not required)

### Quick Start

1. **Clone this repository:**
   ```bash
   git clone <repository-url>
   cd openshift-aufgaben
   ```

2. **Start with task-1:**
   ```bash
   cd task-1
   cat openshift-deployment-tasks.md
   ```

3. **Follow the instructions** in each task's markdown file

4. **Check solutions** (if needed) in the `solution/` folder

---

## 📖 What You'll Learn

### Core Concepts

- **Containerization**: Building efficient Docker images with multi-stage builds
- **Deployments**: Managing application lifecycle in OpenShift
- **Services**: Internal service discovery and load balancing
- **Routes**: Exposing applications externally with HTTPS
- **ConfigMaps**: Storing and injecting configuration data
- **Secrets**: Managing sensitive information securely
- **Volumes**: Mounting data into containers
- **Environment Variables**: Configuring applications dynamically

### Best Practices

- ✅ Never hard-code configuration in images
- ✅ Use environment variables for configuration
- ✅ Store secrets separately from code
- ✅ Use service names for internal communication
- ✅ Implement health checks and resource limits
- ✅ Follow the 12-factor app methodology

---

## 🔒 Solutions

Solution files are provided in each task's `solution/` folder but are **excluded from git** via [`.gitignore`](.gitignore).

**Why?**
- Encourages learning by doing
- Prevents accidental spoilers
- Solutions available locally for reference

**To access solutions:**
- They're already in your local copy
- Check `task-X/solution/` folders
- Each has a detailed README with explanations

---

## 🧪 Testing Your Work

### task-1 - Basic API
```bash
export API_URL=$(oc get route web-service-gin -o jsonpath='{.spec.host}')
curl https://$API_URL/albums
```

### task-2 - With UI
```bash
export API_URL=$(oc get route web-service-gin -o jsonpath='{.spec.host}')
open https://$API_URL
```

### task-3 - With Database
```bash
export API_URL=$(oc get route album-api-route -o jsonpath='{.spec.host}')
curl https://$API_URL/albums
open https://$API_URL
```

---

## 🛠️ Troubleshooting

### Common Issues

**Pods not starting:**
```bash
oc get pods
oc describe pod <pod-name>
oc logs <pod-name>
```

**Service not accessible:**
```bash
oc get service
oc get endpoints
```

**Route not working:**
```bash
oc get route
oc describe route <route-name>
```

**Database connection issues:**
```bash
# Check if PostgreSQL is running
oc get pods -l app=postgres

# Check application logs
oc logs -l app=album-api

# Verify environment variables
oc get deployment album-api -o yaml | grep -A 20 "env:"
```

---

## 📚 Additional Resources

### OpenShift Documentation
- [OpenShift Documentation](https://docs.openshift.com/)
- [Kubernetes Documentation](https://kubernetes.io/docs/)

### Concepts
- [12-Factor App](https://12factor.net/)
- [Container Best Practices](https://docs.openshift.com/container-platform/latest/openshift_images/create-images.html)

### Tools
- [oc CLI Reference](https://docs.openshift.com/container-platform/latest/cli_reference/openshift_cli/getting-started-cli.html)
- [Docker Documentation](https://docs.docker.com/)

---

## 🤝 Contributing

This is a learning repository. Feel free to:
- Report issues or unclear instructions
- Suggest improvements
- Share your learning experience

---

## 📝 License

This project is for educational purposes.

---

## 🎓 Learning Tips

1. **Read the task instructions carefully** before starting
2. **Try to solve problems yourself** before checking solutions
3. **Understand why** something works, not just how
4. **Experiment** with different configurations
5. **Use `oc describe` and `oc logs`** to debug issues
6. **Ask questions** when stuck

---

**Happy Learning! 🚀**

Start with [task-1](task-1/openshift-deployment-tasks.md) and work your way through!