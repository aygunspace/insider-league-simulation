# Insider League Simulation API

This project is a RESTful API built with GoLang that simulates a football league. It follows Premier League rules for standings calculations and includes a prediction algorithm for championship probabilities after the 4th week.

## Architecture
- **Language:** Go (Golang)
- **Design Pattern:** Interface-based design (`LeagueSimulator` interface) and Struct Composition.
- **Data Persistence:** In-memory state management (SQL schema provided separately in `schema.sql`).

## Setup and Run Instructions (Local Deployment)

1. Ensure Go is installed on your machine.
2. Clone or extract the project folder.
3. Open a terminal in the project directory.
4. Run the application:
   ```bash
   go run main.go
5. The server will start locally at http://localhost:8080.