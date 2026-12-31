# Todo Application
Create a Todo application to practice writing Go and to practice and learn CI/CD with a simple project.

## Objectives
- Develop an application in Go
- Practice separation of concerns
- Implement multiple storage backends using interfaces
- Write unit and integration tests
- Learn dependency management and database migrations
- Implement automated testing, builds, and release pipelines

## Development Roadmap
### Phase 1 - Proof of Concept (v0.1.0)
- [ ] CRUD for todos
- [ ] Mark todos as complete
- [ ] In-memory storage
- [ ] Unit testing

### Phase 2 - JSON Persistence (v0.2.0)
- [ ] JSON Serialization and deserialization
- [ ] Filesystem error handling
- [ ] Persistent IDs
- [ ] Automated CI checks

### Phase 3 - SQLite Persistence (v0.3.0)
- [ ] Database schema design
- [ ] Database migrations
- [ ] SQL Queries
- [ ] Dependency management
- [ ] Integration testing

### Phase 4 - Distribution (v1.0.0)
- [ ] Improved user interface
- [ ] Automated release builds
- [ ] Cross-platform binaries
- [ ] Semantic versioning
- [ ] Automated release pipeline

## Architecture
Storage implementations will satisfy a common interface allowing application to use in-memory, JSON, and SQLite storage without significant changes to the applications logic.

## Requirements
- Go
- Git
- Make (optional)

## Building
`go build -o bin/todo ./cmd/todo`

## Running
`go run ./cmd/todo`

## Testing
`go test ./...`
