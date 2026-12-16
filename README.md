
# ToDo App

A task management application built with Go. The project aims to provide a structured way to create, manage, organize, and track tasks while serving as a practical foundation for learning and implementing modern backend development concepts.

The application is currently under development and is planned to evolve from a command-line application into a full-stack application with a REST API, persistent data storage, and a dedicated frontend.

## Project Goals

The primary goal of this project is to build a maintainable and scalable task management application while exploring modern software engineering and backend development practices.

The project focuses on:

- Writing clean, readable, and maintainable Go code.
- Applying structured project architecture and separation of concerns.
- Implementing RESTful API principles.
- Working with relational databases and persistent data storage.
- Understanding HTTP communication and JSON-based data exchange.
- Exploring containerization, automated testing, and application monitoring.

## Current Features

The current command-line application supports the following functionality:

- **Create Tasks** – Create new tasks with an ID, title, and description.
- **Delete Tasks** – Remove existing tasks.
- **List Tasks** – Display all available tasks.
- **Find Tasks** – Retrieve a task by its ID.
- **Update Tasks** – Modify task titles and descriptions.
- **Complete Tasks** – Mark tasks as completed.
- **Reopen Tasks** – Change completed tasks back to an open state.
- **Filter Tasks** – Display tasks based on their completion status.
- **Count Tasks** – Get the total number of tasks.

Tasks are currently stored in memory and are not persisted between application restarts.

## Technology Stack

### Currently Used

- **Go** – Core application logic and task management.
- **Git** – Version control.

### Planned Technologies

- **Gin** – HTTP framework for building the REST API.
- **PostgreSQL** – Relational database for persistent storage.
- **React** – Frontend library for the user interface.
- **TypeScript** – Type-safe frontend development.
- **Vite** – Frontend development tooling.
- **Docker & Docker Compose** – Containerization and development infrastructure.
- **Air** – Automatic application reloading during development.
- **Prometheus & Grafana** – Application monitoring and observability.
- **SonarQube** – Code quality analysis.
- **Bruno** – API development and testing.

## Planned Architecture

The long-term goal is to develop the application into a full-stack system with clearly separated components.

The backend will be responsible for business logic, API endpoints, and database communication. The frontend will provide the user interface and communicate with the backend through HTTP requests using JSON.

The architecture will evolve as the project grows.

## Roadmap

- [ ] Refactor the existing application into a clean backend architecture.
- [ ] Implement an HTTP server using Go.
- [ ] Build a RESTful API with Gin.
- [ ] Implement request validation and structured error handling.
- [ ] Introduce PostgreSQL for persistent data storage.
- [ ] Implement database access and repository patterns.
- [ ] Develop a React frontend with TypeScript and Vite.
- [ ] Connect the frontend to the backend API.
- [ ] Add automated unit and integration tests.
- [ ] Containerize the application using Docker.
- [ ] Introduce logging and monitoring with Prometheus and Grafana.
- [ ] Integrate code quality analysis with SonarQube.

## Getting Started

### Prerequisites

- Go installed on your system.
- Git installed on your system.

### Clone the Repository

```bash
git clone https://github.com/Asmali40/ToDo-App.git
cd ToDo-App
```

### Run the Application

```bash
cd cmd/api
go run .
```

## Project Status

This project is actively being developed. Features and architecture are expected to evolve as new backend concepts and technologies are introduced.

The repository serves both as a software development project and as a practical learning environment for modern Go backend development.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
