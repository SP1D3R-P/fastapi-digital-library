import fastapi 
from fastapi import status , HTTPException

from typing import Annotated , Optional 
import pydantic
from pydantic import Field , field_validator

from model import books

UpdateRoute = fastapi.APIRouter(prefix="/Library")

class UpdateValue(pydantic.BaseModel):
    
    title : Optional[Annotated[str,Field(min_length=1)]] = None 
    author : Optional[str] = None
    year : Optional[Annotated[int,Field(ge=2026,le=1000)]] = None 
    # International Standard Book Number [https://en.wikipedia.org/wiki/ISBN]
    isbn : Optional[str] = None 

    @field_validator('isbn',mode="after")
    @classmethod
    def validate_isbn_length(cls, v: str):  
        if v is None : return v 
        if len(v) not in [10, 13]:
            raise ValueError("ISBN must be exactly 10 or 13 characters long")
        return v


db = books.BookModel()

@UpdateRoute.put("/update/{book_id}",tags=["Library"],description="Update the Book's Details Given it's Id",status_code=status.HTTP_200_OK,response_model=books.Book )
def update(book_id : int , r : UpdateValue):

    result = db.update(book_id,{key : value for key , value in r.model_dump().items() if value != None })

    if result != None :
        return result

    return HTTPException(
        status_code=status.HTTP_404_NOT_FOUND,
        detail=f"Book Id {book_id} Not Found."
    )