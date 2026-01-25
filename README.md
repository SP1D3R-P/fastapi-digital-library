# fastapi-digital-library

# Digital Library API

A robust, RESTful API built with **FastAPI** designed to manage a library's digital catalog. This project demonstrates high-standard data validation using **Pydantic**, custom error handling for edge cases, and middleware integration for performance tracking and logging.

---

## Features

* **Strict Data Integrity**: Uses Pydantic models to enforce business rules on book data.
* **Full CRUD Support**: Seamlessly Create, Read, Update, and Delete book records.
* **Traffic Metadata Tracking**: Custom middleware logs user-agent strings and measures server processing time.
* **Custom Exception Handling**: Returns clear, actionable JSON error messages for duplicate entries or missing resources.
* **Interactive Documentation**: Integrated OpenAPI (Swagger) support for easy testing.

---



## API Endpoints

All library endpoints are grouped under the `Library` tag for organized documentation.

| Method | Endpoint | Description |
| --- | --- | --- |
| **POST** | `/books/` | Add a new book to the library. |
| **GET** | `/books/` | Retrieve the full list of books. |
| **GET** | `/books/{id}` | Retrieve details of a specific book. |
| **PUT** | `/books/{id}` | Update an existing book's details. |
| **DELETE** | `/books/{id}` | Remove a book from the system. |

### Error Handling

The API is designed to fail gracefully. Instead of generic server errors, it returns specific status codes:

* **400 Bad Request**: Triggered if an ID is duplicated or if the publication year is in the future (post-2026).
* **404 Not Found**: Triggered when attempting to update or delete an ID that does not exist in the in-memory database.

---

## Advanced Features


To monitor traffic and performance, a global middleware function is implemented:

1. **Identity Tracking**: Every request captures the `User-Agent` from the headers and logs it to the console:
`[LOG] Request received from: <User-Agent-String>`
2. **Performance Headers**: The server calculates the exact processing time for each request and injects it into the response headers as `X-Process-Time`.

---

## Installation & Setup

1. **Clone the repository**
```bash
git clone https://github.com/SP1D3R-P/fastapi-digital-library.git

```


2. **Install dependencies**
```bash
make build

```


3. **Run the server**
```bash
make run

```


4. **Access the Documentation**
Open your browser and navigate to `http://127.0.0.1:8000/docs` to interact with the API via the Swagger UI.

---
