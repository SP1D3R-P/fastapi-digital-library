

import fastapi
from fastapi import HTTPException
from fastapi.responses import JSONResponse
from fastapi import status
from model.books import BookModel , Book


db = BookModel()
DeleteRoute = fastapi.APIRouter(prefix="/Library")


@DeleteRoute.delete("/delete/{book_id}",
                tags=["Library"],
                description="Delete a Book From the Base; Given it's Id",
                response_model=Book,
                status_code=status.HTTP_200_OK
            )
def delete(book_id : int ) : 
    result = db.remove(id=book_id)
    if result != None :
        return result
    
    return HTTPException(
        status_code=status.HTTP_404_NOT_FOUND,
        detail=f"Book Id {book_id} Not Found."
    )