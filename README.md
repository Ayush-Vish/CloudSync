# ☁️ **CloudSync: A Distributed Storage Cloud**

![alt text](image.png)


**CloudSync** is a distributed cloud storage solution that enables users to **lend their unused storage space**, creating a **decentralized, scalable, and secure storage network**.
It is designed as a **distributed file system** for large-scale, data-intensive applications — offering **fault tolerance**, **high aggregate performance**, and **metadata efficiency**.

---

## 📖 **Project Overview**

CloudSync is composed of two primary components:

### 🧠 **Master Node (Go)**

The **control plane** of the entire system.

* Responsible for all **file system metadata**.
* Handles **agent health monitoring**, **chunk placement**, and **security**.
* Does **not** handle file data directly (avoiding bottlenecks).

### 💾 **Agent Node (Go Client)**

A **lightweight client** that runs on user-provided machines.

* Manages the **physical storage** of file chunks on its local disk.
* Communicates with the master via **heartbeats**.
* Performs **data transfers** as instructed by the master.

---

## 🏗️ **System Architecture**

The architecture **separates metadata management** from **data flow**.

* The master keeps all file metadata **in-memory** for high-speed lookups.
* **Durability** is ensured through a **persistent operation log** and **periodic checkpointing**.
* Agent information (for identity and incentives) is persisted in **PostgreSQL**.

```mermaid
graph TD
    subgraph Master Node
        A[gRPC Service]
        B{In-Memory Metadata<br>(Files, Chunks, Locations)}
        C[(Operation Log<br>& Checkpoints)]
        D[(PostgreSQL DB<br>Agent Info & Incentives)]
    end

    subgraph User
        E[Application / Uploader]
    end
    
    subgraph Storage Agents
        F[Agent 1]
        G[Agent 2]
        H[Agent N...]
    end

    E -- 1. Get File Manifest --> A
    A -- 2. Read from RAM --> B
    A -- 3. Return Manifest --> E
    E -- 4. Read/Write Chunks --> F
    E -- 4. Read/Write Chunks --> G
    E -- 4. Read/Write Chunks --> H

    A -- Manages --> D
    B -- Persists to --> C
    A -- Heartbeats & Instructions --> F
    A -- Heartbeats & Instructions --> G
    A -- Heartbeats & Instructions --> H
```

---

## ✨ **Key Features**

* ⚡ **High-Performance Metadata:**
  Master node stores all file and chunk metadata in **RAM** for ultra-fast lookups.

* 🛡️ **Fault Tolerance:**
  Chunk **replication** ensures data availability and resilience against agent failures.

* 🔐 **Data Integrity:**
  Each chunk is validated using **SHA-256 checksums** to detect corruption.

* 📦 **Efficient Chunking:**
  Files are split into **fixed-size chunks (e.g., 64MB)**, enabling **parallel uploads** and **resumable transfers**.

* 💰 **Incentive System:**
  Agents are tracked in a **PostgreSQL database**, setting the foundation for future **storage-based reward mechanisms**.

---

## 🧰 **Technology Stack**

| Layer                        | Technology                                      |
| ---------------------------- | ----------------------------------------------- |
| **Master Node (Backend)**    | Go                                              |
| **Agent (Client)**           | Go (with Survey CLI)                            |
| **Metadata Store**           | In-memory store + Operation Log + Checkpointing |
| **Agent/Incentive DB**       | PostgreSQL                                      |
| **Communication**            | gRPC                                            |
| **Infrastructure & Testing** | Docker, Docker Compose                          |

---

## 🗺️ **Project Roadmap**

<details>
<summary><strong>Click to expand the detailed plan</strong></summary>

### **Week 1–3: Core Design & Authentication**

* ✅ Research distributed file system architectures
* ✅ Design modular in-memory metadata management system
* ✅ Set up monorepo and gRPC API contracts
* ✅ Implement agent registration with JWT-based authentication
* ✅ Implement automatic token refresh mechanism

---

### **Week 4: Agent & Registration MVP**

* ✅ Build cross-platform agent CLI in Go
* ✅ Implement interactive registration via MAC address & local config
* ✅ Implement agent heartbeat mechanism

---

### **Week 5: In-Memory Metadata System**

* ☐ Implement in-memory store for file/chunk metadata
* ☐ Implement durable append-only operation log
* ☐ Implement checkpointing for fast master recovery
* ☐ Integrate metadata manager into gRPC service

---

### **Week 6: Chunking & Upload Workflow**

* ☐ Implement 3-step upload (InitiateUpload → UploadChunk → FinalizeUpload)
* ☐ Implement client-side chunking with SHA-256 checksums
* ☐ Implement master’s agent selection for chunk placement

---

### **Week 7: Re-Replication & Fault Tolerance**

* ☐ Detect under-replicated chunks from heartbeats
* ☐ Instruct re-replication across healthy agents
* ☐ Add checksum verification to detect corruption

---

### **Week 8: Testing & Simulation**

* ☐ Write `docker-compose.yml` for multi-agent simulation
* ☐ Create automated upload benchmark harness
* ☐ Perform load testing (100+ agents)
* ☐ Document architecture, APIs, and setup instructions

</details>

---

## 🚀 **Getting Started**

### **Prerequisites**

* Go 1.22+
* Docker & Docker Compose
* PostgreSQL 14+

---

### **Clone the Repository**

```bash
git clone https://github.com/Ayush-Vish/CloudSync.git
cd CloudSync
```

---

### **Start the Master Node & Database**

```bash
make run-master
```

This starts the **master server** and a **PostgreSQL instance**.

---

### **Register a New Agent**

In a separate terminal:

```bash
make run-agent ARGS="register"
```

You’ll be guided through an **interactive registration** workflow.

---

### **Start the Agent**

Once registered, start the agent and begin sending heartbeats:

```bash
make run-agent ARGS="start"
```

---

## 🧩 **Summary**

| Component       | Language   | Role                                    |
| --------------- | ---------- | --------------------------------------- |
| **Master Node** | Go         | Metadata, coordination, fault detection |
| **Agent**       | Go         | Storage, replication, heartbeats        |
| **DB**          | PostgreSQL | Agent tracking and incentive records    |
| **Comm**        | gRPC       | High-performance RPC communication      |
| **Infra**       | Docker     | Simulated multi-node deployment         |

---

