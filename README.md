# Nebflix Frontend

#### Goland + Gin

**Nebflix** is a lightweight web app that lets you keep a personal watch-list of movies and TV series.

---
## Table of Contents

1. [Project Overview](#project-overview)
2. [Features](#features)
3. [Tech Stack](#tech-stack)
4. [Architecture](#architecture)
5. [Getting Started](#getting-started)
    - [Prerequisites](#prerequisites)
    - [Installation](#installation)
    - [Running the Application](#running-the-application)
6. [Endpoints](#endpoints)
7. [Testing](#testing)
8. [License](#license)
9. [Contributing](#contributing)

---
## Project Overview

**Goal:** Creating an app capable of keeping track of users watch status and let them share it

---
## Features

- WIP


---
## Tech Stack

| Layer | Library | Version | Reason |
|-------|---------|---------|--------|
|**Language**| Go |1.27|--|
|**Web Framework**|Gin|1.12.0|--|
|**Database**|none|0|--|
|**ORM**|none|0|--|
|**Logger**|none|0|--|


---
## Architecture

```mermaid
architecture-beta
    group frontend(cloud)[Frontend]
    service web(internet)[Website] in frontend
    
    group backend(disk)[Backend]
    service api(server)[Api-v1] in backend
    service internal(server)[Internal] in backend
    
    web:L --> R:api
    api:B --> T:internal
```

---
## Getting Started

### Prerequisites

| Item | Minimum | Recommended |
|------|---------|-------------|
| Go | 1.27 | LTS |
| Database | - | - |

### Installation

- Clone the repository and download dependencies

```bash
# Clone the repository
git clone https://github.com/Nebuska/nebflix.git
# move inside the project
cd nebflix
# Install dependencies
go mod download
```

### Running the Application

```bash
go tool task
```

---
## Api Documentation

### Endpoints

| Method | Path                   | Description                         | Auth Required |
|--------|------------------------|-------------------------------------|---------------|
| GET   | /api/v1/media/movies       | Get first 50 movies                   | No            |
| POST   | /api/v1/media/series          | Get first 50 series           | No            |

---
## Testing

There is no testing available

---
## License

### [Custom Proprietary License](LICENSE)

Copyright © 2026 Nebuska. All rights reserved.

Permission is granted to view and inspect the source code of this repository.

Contributions through pull requests are welcome, subject to the repository owner's approval.

No permission is granted to use, copy, modify, distribute, sublicense, publish, or commercially exploit this software, in whole or in part, outside the original project without prior written permission from the copyright holder.

This restriction applies to personal, educational, and commercial use.

Submitting a contribution does not grant the contributor any right to use the project outside its original scope. Contributors retain ownership of their original contributions unless otherwise agreed, but grant the project owner permission to incorporate and distribute accepted contributions as part of the project.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND.

---
## Contributing

We welcome contributions! Please follow these steps:
1. Read [Contribution guidelines](CONTRIBUTING.md) and [Contributor License Agreement](CLA.md)
2. Fork the repo and create a feature branch. 
3. Make your update. 
4. Create a complete copy of [`CLA.md`](CLA.md) and save it as `cla-signatures/CLA-[GITHUB_USERNAME].md`. 
5. Replace the placeholders on CLA with your information.
6. Open a pull request against `main` and describe change.
7. Wait for review and approval.


**Important:**
- A CLA signature is required for every contributor before their first contribution can be merged. 
- Contributors do not need to submit another signature for subsequent contributions unless the CLA is updated and renewed acceptance is requested. 
- Pull requests without a valid CLA acceptance will not be merged. 
- Submitting a contribution does not grant permission to use this project's source code outside the original project.

Thank you for respecting the project's licensing terms and helping make it better!