# Inventory Management (starter project)

This project builds an Inventory Management API using [Go](https://go.dev/), the [Gin](https://github.com/gin-gonic/gin) framework, and [GORM](https://gorm.io/index.html) for database operations. 

## Features
 - CRUD API endpoints
 - Pagination for inventory
 - Filtering and sorting inventory items
 - Rate limiting the requests to the API
 - Swagger documentation of API

## Instructions

1. Clone this project to your local machine and install the dependencies using `npm install` or `yarn`.

2. Set up a PostgreSQL database on your local machine.

    #### Database Setup

    This project uses PostgreSQL as its database.

    #### a. Install PostgreSQL

    Install PostgreSQL on your system if it is not already installed.

    #### b. Create the database and user

    Open the PostgreSQL terminal:

    ```bash
    sudo -u postgres psql
    ```

    Execute the following SQL commands, replacing `your_password` with a password of your choice:

    ```sql
    CREATE USER inventory_user WITH PASSWORD 'your_password';

    CREATE DATABASE inventory_db OWNER inventory_user;

    \q
    ```

    #### c. Configure environment variables

    Create a `.env` file in the project root directory:

    ```env
    DATABASE_URL=host=localhost user=inventory_user password=your_password dbname=inventory_db port=5432 sslmode=disable
    ```

    Replace `your_password` with the password you chose in Step 2.

3. Run the application

    Install dependencies and start the application:

    ```bash
    go mod download
    go run .
    ```

    *The application will connect to PostgreSQL, create the required tables through GORM AutoMigrate, and seed the initial inventory data if the database is empty.*

4. API documentation -  Once the application is running, visit: http://localhost:8080/swagger/index.html

