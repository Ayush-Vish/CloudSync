
# ☁️ CloudSync: Distributed Storage Cloud

[](https://www.google.com/search?q=https://github.com/Ayush-Vish/CloudSync/actions)
[](https://opensource.org/licenses/MIT)
[](https://github.com/Ayush-Vish/CloudSync/discussions)

> **CloudSync: Decentralize the cloud. Own your storage.**

CloudSync is a distributed cloud storage solution that enables users to lend their unused storage space to others, creating a decentralized, scalable, and secure storage network. The system is orchestrated by a master node that manages storage nodes (agents) across LANs and public networks. Users can either contribute excess storage or utilize the collective storage pool according to their needs.

-----

## Key Points to Consider:

1. **Consistency** :  Strong consistency for a user means the system should behave as if the user is talking to a single server in spite of behind the scene they are in 1000s.
2. **Parallel performance** -> can be done using chunking during write and fetching parallely during Read.

3. **Fault-tolerant (through replication)** -> The Agent Should be highly available ,i.e. even if a few servers fail, it should continue working without any change for the end-user. 

-----

## 📖 Project Overview

CloudSync is composed of four main components that work together to create a seamless decentralized storage experience:

1.  **Master Node**: The control plane responsible for orchestrating storage, managing metadata, coordinating uploads/downloads, monitoring node health, and enforcing security and incentive logic.
2.  **Agent (Node Client)**: Lightweight client software running on user devices. It reports available storage, handles encrypted file chunks, and communicates securely with the master node.
3.  **Frontend**: The user-facing dashboard for account management, monitoring storage usage, managing files, and tracking earnings.
4.  **Infrastructure**: Scripts and configurations for automated deployment, security hardening, monitoring, and scaling across different environments.

### System Architecture

```mermaid
graph TD
    A[User] -- Manages Files/Storage --> B[Frontend - React];
    B -- REST/GraphQL API --> C[Master Node - Go];
    C -- Manages Metadata --> D[(PostgreSQL DB)];
    C -- Orchestrates Agents --> E[Agent 1 LAN];
    C -- Orchestrates Agents --> F[Agent 2 Public];
    C -- Orchestrates Agents --> G[Agent N...];
    E -- Stores Encrypted Chunks --> H[Local Storage 1];
    F -- Stores Encrypted Chunks --> I[Local Storage 2];
    G -- Stores Encrypted Chunks --> J[Local Storage N];
```

## ✨ Key Features

  - **Decentralized Storage**: Leverages a distributed network of nodes for high availability, redundancy, and scalability.
  - **Incentive System**: Rewards users with credits or tokens for lending their unused storage space to the network.
  - **Secure Data Handling**: Implements client-side end-to-end encryption, data sharding, and secure networking protocols to protect user data.
  - **Fault Tolerance**: Achieves high durability through intelligent data replication and automated failover mechanisms that re-replicate data from failing nodes.
  - **User Dashboard**: Provides an intuitive web interface for managing storage, monitoring earnings, and performing file operations with ease.

## 🛠️ Technology Stack

  - **Backend (Master Node)**: **Go** (for high performance and concurrency)
  - **Agent (Node Client)**: **Go** (for creating lightweight, cross-platform binaries)
  - **Frontend**: **React** (Next.js) + **TailwindCSS** / **Chakra UI**
  - **Database**: **PostgreSQL** (for relational metadata) / **Redis** (for caching & queues)
  - **Communication**: **gRPC** (for internal services) & **REST API** (for frontend)
  - **Infrastructure**: **Docker**, **Docker Compose**, **Kubernetes**, **Terraform**, **GitHub Actions**
  - **Monitoring**: **Prometheus**, **Grafana**, **Loki**

## 🗺️ Project Roadmap (2-Month Plan)

\<details\>
\<summary\>\<strong\>Click to expand the 8-week development plan\</strong\>\</summary\>

### **Week 1-2: Project Setup & Core Design**

  - [x] Define system architecture and component boundaries.
  - [x] Research existing distributed storage protocols (IPFS, Sia, Storj).
  - [x] Set up monorepo structure with `master-node/`, `agent/`, `frontend/`, `infra/`.
  - [x] Design data models and API contracts using OpenAPI/gRPC specs.
  - [x] Finalize core technology stack.

### **Week 3: Master Node MVP**

  - [x] Implement registration and JWT-based authentication for agents.
  - [ ] Implement REST/gRPC API endpoints for:
      - Agent heartbeat and status reporting.
      - Storage registration and allocation.
      - File upload/download initiation.
  - [ ] Develop metadata storage logic using PostgreSQL.
  - [ ] Create a basic CLI for administrative actions (e.g., listing nodes).

### **Week 4: Agent MVP**

  - [ ] Build a cross-platform CLI/daemon for the node client in Go.
  - [ ] Implement agent registration and periodic heartbeats with the master node.
  - [ ] Handle storage offers, reservations, and the physical storage of file chunks.
  - [ ] Implement local encryption for storing file chunks at rest.
  - [ ] Add automated startup and error handling logic.

### **Week 5: Frontend MVP**

  - [ ] Set up user authentication (JWT/OAuth).
  - [ ] Build a dashboard for:
      - Account management and profile settings.
      - Viewing available/used storage metrics.
      - A simple UI for file uploads and downloads.
      - Overview of earnings and incentives.
  - [ ] Integrate frontend components with the master node APIs.

### **Week 6: Infra & Orchestration**

  - [ ] Dockerize all components (`master-node`, `agent`, `frontend`).
  - [ ] Write `docker-compose.yml` for local development.
  - [ ] Set up a basic monitoring stack (Prometheus, Grafana).
  - [ ] Implement a CI/CD pipeline using GitHub Actions for building and testing.

### **Week 7: Advanced Features & Security**

  - [ ] Implement file sharding, replication, and reassembly logic in the master node and clients.
  - [ ] Enforce end-to-end encryption for data in transit (TLS) and at rest (AES-256).
  - [ ] Develop a node scoring algorithm for fair allocation and incentive calculation.
  - [ ] Add basic security measures like API rate limiting.

### **Week 8: Testing, Polish & Documentation**

  - [ ] Write comprehensive unit, integration, and end-to-end tests.
  - [ ] Conduct load and fault-tolerance testing (e.g., simulate node failures).
  - [ ] Refine the frontend UX/UI and add helpful dashboard visualizations.
  - [ ] Write detailed documentation for users, node operators, and contributors.
  - [ ] Prepare for a public beta/demo release.

\</details\>

## 📂 Directory Structure

```
CloudSync/
│
├── master-node/      # Backend service for orchestration (Go)
├── agent/            # Node client software (Go)
├── frontend/         # Web dashboard (React)
├── infra/            # Deployment & infrastructure scripts (Docker, K8s)
├── docs/             # Specifications, architecture, and API documentation
└── README.md
```

## 🚀 Getting Started

### Prerequisites

  - Go `1.22`+
  - Node.js `20`+
  - Docker & Docker Compose
  - PostgreSQL `14`+

### Running Locally

1.  **Clone the repository**

    ```sh
    git clone https://github.com/Ayush-Vish/CloudSync.git
    cd CloudSync
    ```

2.  **Run the entire stack using Docker Compose**
    This will build and start the master node, the database, and the frontend.

    ```sh
    docker-compose up --build
    ```

3.  **Access the Frontend**

      - Open your browser and navigate to `http://localhost:3000`.

4.  **Join the Network as a Storage Agent**

      - First, build the agent binary:
        ```sh
        cd agent
        go build -o cloudsync-agent .
        ```
      - Register your agent with the master node running on your local machine:
        ```sh
        ./cloudsync-agent register --api-url http://localhost:8080 --storage-path /path/to/your/storage
        ```
      - Once registered, start the agent to begin offering storage:
        ```sh
        ./cloudsync-agent start
        ```


## References

1. https://www.acupofcode.me/2021/01/designing-distributed-file-storage.html

## 🤝 Contributing

Contributions are what make the open-source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

1.  Fork the Project.
2.  Create your Feature Branch (`git checkout -b feature/AmazingFeature`).
3.  Commit your Changes (`git commit -m 'Add some AmazingFeature'`).
4.  Push to the Branch (`git push origin feature/AmazingFeature`).
5.  Open a Pull Request.

Please ensure your code is well-tested and follows the existing code style.

## 📜 License

Distributed under the MIT License. See `LICENSE` for more information.

-----

