


import fastapi
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse
from fastapi import status

import time 

from view import create
from view import delete
from view import update
from view import read

app = fastapi.FastAPI()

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

