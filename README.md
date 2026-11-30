# GoPeers – Peer-to-Peer File Sharing Network

GoPeers is a peer-to-peer (P2P) file-sharing network implemented in Go (Golang). The project explores distributed file sharing through coordinator-based peer discovery, seed peers, and regular peers that download files in chunks.

## Project Overview

The system consists of three main components:

- **Coordinator:** Manages peer coordination and connectivity.
- **Seed Peer:** Shares files with other peers in the network.
- **Regular Peer:** Downloads files from seed peers and can optionally continue serving as a seed after downloading.

The project also supports multi-seed downloading and file integrity verification through hash comparison.

## Technologies Used

- Go (Golang)
- Peer-to-peer networking
- Distributed systems concepts
- File chunking and transfer
- Hash-based file integrity verification

## Running the Project

### Prerequisites

- Go installed on your system
- A terminal or command-line interface

### 1. Start the Coordinator

Open the first terminal:

```bash
go run . coordinator --listen 127.0.0.1:9002
```

### 2. Start a Seed Peer

Open a second terminal:

```bash
go run . seed --listen 127.0.0.1:9000 --cdest 127.0.0.1:9002 --file ./tests/hello.zip --chunk-size 1024
```

### 3. Start a Regular Peer

Open a third terminal:

```bash
go run . regular --listen 127.0.0.1:9001 --cdest 127.0.0.1:9002 --output-dir ./tests/output --filename hello.zip --chunk-size 1024
```

### 4. Multi-Seed Downloading

Start additional seed peers for the same file using different ports to enable multi-seed downloading.

To allow a regular peer to remain online as a seed after completing its download, add the following flag to the regular peer command:

```bash
--altruistic=true
```

### 5. Verify File Integrity

After downloading, compare the hash of the original file with the downloaded file:

```bash
bash ./tests/compare_hash.sh ./tests/hello.zip ./tests/output/hello.zip
```

## Development History

GoPeers was initially developed as a collaborative project as part of graduate computer science coursework. This repository also serves as a personal development space for continued improvements, modifications, and experimentation with peer-to-peer networking and distributed systems.

### Original Contributors

- Carter Ptak
- Samrudhi Yadgude
- Umaima Nisar
- Brian Williams