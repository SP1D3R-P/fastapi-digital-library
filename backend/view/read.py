import fastapi 
from fastapi import status , HTTPException

from model import books
from typing import List
from pydantic import BaseModel


db = books.BookModel()
ReadRoute = fastapi.APIRouter(prefix="/Library")

class Books(BaseModel):
    books : List[books.Book]

@ReadRoute.get("/view/{book_id}",
        tags=["Library"],
        description="View a Single Book Given it's Id",
        response_model=books.Book,
        status_code=status.HTTP_200_OK
    )
def View(book_id : int ):
    result = db.get(id=book_id)
    
    if result != None : 
        return result

    raise HTTPException(
        status_code=status.HTTP_404_NOT_FOUND,
        detail=f"Book Id({book_id}) Not Found."
    )
    

@ReadRoute.get("/view",tags=["Library"],description="View All Book",response_model=Books,status_code=status.HTTP_200_OK)
def View_All():
    return Books(books=db.get()) # It will never throw Any error