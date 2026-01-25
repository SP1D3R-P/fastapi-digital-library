

import fastapi 
from fastapi import status
from fastapi import HTTPException
from fastapi.responses import JSONResponse

from pydantic import BaseModel , Field , field_validator
from typing import Annotated

from model.books import BookModel , Book , BookRequiredField

db = BookModel()

CreateRoute = fastapi.APIRouter(prefix="/Library")

# Database
db = BookModel()

db2 = BookModel()
@CreateRoute.post("/create",tags=["Library"],description="Create a New Book and Append to Database",response_model=Book,status_code=status.HTTP_201_CREATED)
def Create(r : BookRequiredField ):
    appended : Book = db.append(
        title=r.title,
        author=r.author,
        year=r.year,
        isbn=r.isbn
    )
    print(db2.get())
    print(db.get())
    if appended != None : 
        return JSONResponse(
            appended.model_dump(),
            status_code=status.HTTP_201_CREATED
        )
    raise HTTPException(
        status_code=status.HTTP_400_BAD_REQUEST,
        detail=f"Book Id(International Standard Book Number) : {r.isbn} Already Exists"
    )