


import fastapi
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from fastapi import status

import time 

from view import create
from view import delete
from view import update
from view import read

from model import books

app = fastapi.FastAPI()


# Dummy Data 
dummy_data = [
  {
    "title": "The Silent Horizon",
    "author": "Elena Vance",
    "year": 2021,
    "isbn": "1234567890"
  },
  {
    "title": "Echoes of the Void",
    "author": "Marcus Thorne",
    "year": 1998,
    "isbn": "9780123456789"
  },
  {
    "title": "Quantum Gardening",
    "author": "Dr. Sarah Pavey",
    "year": 2024,
    "isbn": "0987654321"
  },
  {
    "title": "The Medieval Algorithm",
    "author": "Brother Thomas",
    "year": 1345,
    "isbn": "9781111111111"
  },
  {
    "title": "FastAPI Mastery",
    "author": "Tiago Smith",
    "year": 2023,
    "isbn": "5556667778"
  },
  {
    "title": "Under the Neon Rain",
    "author": "K. J. Aris",
    "year": 2010,
    "isbn": "9783334445556"
  },
  {
    "title": "History of Forgotten Names",
    "author": "Julian Gray",
    "year": 1850,
    "isbn": "4445556667"
  },
  {
    "title": "The Last Binary Tree",
    "author": "Linus Volt",
    "year": 2026,
    "isbn": "9789990001112"
  },
  {
    "title": "Whispers in the Code",
    "author": "Ada Lovelace II",
    "year": 2019,
    "isbn": "2223334445"
  },
  {
    "title": "Cooking with Pythons",
    "author": "Monty Cleese",
    "year": 1970,
    "isbn": "9788887776665"
  }
]

db = books.BookModel()
for book in dummy_data :
    db.append(
        **book
    )


@app.exception_handler(RequestValidationError)
async def validation_exception_handler(request: fastapi.Request, exc: RequestValidationError):
    errors = exc.errors()
    
    custom_errors = []
    for error in errors:
        custom_errors.append({
            "field": error["loc"][-1],
            "message": error["msg"],
            "input": error.get("input")
        })

    return JSONResponse(
        status_code=status.HTTP_400_BAD_REQUEST,
        content={
            "status": "Error",
            "message": "Data validation failed",
            "details": custom_errors
        },
    )

@app.middleware("http")
async def middleware_logging(request: fastapi.Request, call_next):
    start_time = time.time()

    user_agent = request.headers.get("user-agent")
    if user_agent :
        print(f"[LOG] Request received from: {user_agent}")
    else : 
        print(f"[LOG] Request received from: Unknown Agent")

    response = await call_next(request)

    process_time = time.time() - start_time

    response.headers["X-Process-Time"] = str(process_time)
    return response

app.include_router(create.CreateRoute)
app.include_router(delete.DeleteRoute)
app.include_router(update.UpdateRoute)
app.include_router(read.ReadRoute)

