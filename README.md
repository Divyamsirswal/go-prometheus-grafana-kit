# Go Observable Service with Prometheus & Grafana

[![Go Version](https://img.shields.io/badge/Go-1.18%2B-blue.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=flat-square)](http://makeapullrequest.com)

A complete, production-ready template for building an observable Go web service. This project uses the **Echo framework** to create a high-performance API that exposes key performance indicators (KPIs) as **Prometheus metrics**. The included configurations for Prometheus and a pre-built **Grafana dashboard** provide an out-of-the-box monitoring solution.

This repository is designed to be a learning resource and a starting point for building robust, monitored Go applications.

---

## 🏛️ Architecture Flow

The project follows a standard, decoupled observability pattern. The data flows from the application to the dashboard as illustrated below.

```mermaid
graph TD
    subgraph "Your Machine (Host)"
        A[Go Echo Service<br>localhost:8080] -->|Exposes| B{/metrics Endpoint};
        B -->|Scrapes every 5s| C[Prometheus Server<br>localhost:9090];
    end

    subgraph "Docker Container"
        D[Grafana Dashboard<br>localhost:3000];
    end

    C -->|Queries data via<br>host.docker.internal| D;

    style A fill:#00ADD8,stroke:#333,stroke-width:2px,color:#fff
    style C fill:#E6522C,stroke:#333,stroke-width:2px,color:#fff
    style D fill:#F46800,stroke:#333,stroke-width:2px,color:#fff
```

---

## ✨ Key Features

-   **Go Web Service**: A simple, high-performance web server using the [Echo](https://echo.labstack.com/) framework.
-   **Custom Metrics**: Exposes crucial application metrics via a `/metrics` endpoint.
    -   `myapp_total_requests`: Total number of HTTP requests processed.
    -   `myapp_request_latency_seconds`: A histogram of request durations.
    -   `myapp_error_count`: Total number of failed requests (HTTP 500).
-   **Prometheus Integration**: Includes a pre-configured `prometheus.yml` for scraping the Go service.
-   **Grafana Dashboard**: A ready-to-import `grafana-dashboard.json` file to instantly visualize:
    -   Average Request Latency
    -   Error Rate (%)
    -   Requests Per Second (RPS)

---

## 🛠️ Prerequisites

Before you begin, ensure you have the following tools installed on your system:

-   [**Go**](https://go.dev/doc/install) (version 1.18 or newer)
-   [**Prometheus**](https://prometheus.io/download/)
-   [**Docker**](https://docs.docker.com/get-docker/) (for running Grafana)
-   [**Git**](https://git-scm.com/downloads)

---

## 🚀 Quick Start Guide

Follow these steps to get the full observability stack running on your local machine.

### 1. Clone the Repository

```bash
git clone [https://github.com/your-username/go-observable-service.git](https://github.com/your-username/go-observable-service.git)
cd go-observable-service
```

### 2. Run the Go Service

Open a terminal window and run the application.

```bash
go run main.go
```
* ✅ The service is now running on `http://localhost:8080`.
* ✅ Metrics are exposed at `http://localhost:8080/metrics`.

### 3. Run Prometheus

Open a **second terminal window**. Navigate to your Prometheus installation directory and start it using the configuration file from this repository.

```bash
# Make sure to provide the correct absolute path to the prometheus.yml file
# On macOS or Linux:
./prometheus --config.file=/path/to/your/cloned/repo/prometheus.yml

# On Windows:
prometheus.exe --config.file=C:\path\to\your\cloned\repo\prometheus.yml
```
* ✅ Prometheus is now running on `http://localhost:9090`.
* ✅ Verify that the `go-app` target is **UP** in the Prometheus UI under **Status > Targets**.

### 4. Run Grafana

Open a **third terminal window** and run Grafana using Docker.

```bash
docker run -d --name=grafana -p 3000:3000 grafana/grafana-oss
```
* ✅ Grafana is now running on `http://localhost:3000`.

---

## ⚙️ Grafana Configuration

### 1. Log In to Grafana

-   Navigate to `http://localhost:3000`.
-   Log in with the default credentials: **Username**: `admin`, **Password**: `admin`.
-   You will be prompted to set a new password.

### 2. Add Prometheus Data Source

-   From the side menu, go to **Configuration (gear icon) > Data Sources**.
-   Click **Add data source** and select **Prometheus**.
-   Set the **URL** to `http://host.docker.internal:9090`. This special Docker DNS name allows the Grafana container to connect to services running on your host machine.
-   Click **Save & Test**. You should see a green success notification.

### 3. Import the Dashboard

-   From the side menu, go to **Dashboards (four squares icon)**.
-   Click the **New** button in the top right and select **Import**.
-   Click **Upload JSON file** and select the `grafana-dashboard.json` file from this repository.
-   Click **Import**.

* 🎉 Your pre-built dashboard is now live!

---

### 4. Generate Traffic

To see the dashboard populate with data, you need to send requests to the Go service. Open a new terminal and run the following command to send a request every half-second:

```bash
while true; do curl http://localhost:8080; echo; sleep 0.5; done
```

Watch your Grafana dashboard come to life with real-time metrics.

---

## 📁 Project Structure

```
.
├── go.mod                # Go module definition
├── go.sum                # Go module checksums
├── main.go               # The main application code
├── prometheus.yml        # Configuration for Prometheus
├── grafana-dashboard.json # Pre-built Grafana dashboard model
└── README.md             # This file
```

---

## 📄 License

This project is distributed under the MIT License. See the `LICENSE` file for more information.