

from typing import Annotated
from typing_extensions import Self , Optional , List , Dict , Tuple , Union
import pydantic
from pydantic import field_validator , Field , AfterValidator

from uuid import UUID
from model.utils import IdGen , Singleton
from pprint import pformat

def raise_(ex):
    raise ex

class BookRequiredField(pydantic.BaseModel):
    title : Annotated[str,Field(min_length=1)]
    author : str
    year : Annotated[int,Field(ge=1000,le=2026)]
    # International Standard Book Number [https://en.wikipedia.org/wiki/ISBN]
    isbn : str 

    @field_validator('isbn',mode="after")
    @classmethod
    def validate_isbn_length(cls, v: str):
        if len(v) not in [10, 13]:
            raise ValueError("ISBN must be exactly 10 or 13 characters long")
        return v

class Book(BookRequiredField) : 
    """Book Model to store books"""
    # Constraints: 
    #    title must not be empty. 
    #    year must be within the range 1000 to 2026. 
    #    isbn must be a valid length (10 or 13 characters). 
    
    # https://docs.pydantic.dev/latest/concepts/validators/#field-validators
    id : Annotated[int,Field(ge=1)]
    _deleted : bool = False
    
    @property
    def deleted(self : Self ) -> bool:
        return self._deleted
    
    def delete(self : Self ):
        self._deleted = True 
        

type Id = Union[str, int, UUID] 
type InMemDB[T] = Dict[Id,T]


class BookModel : 
    """Currently Using In-Memory DB(a.k.a dict )"""
    __metaclass__ = Singleton

    def __new__(cls):
        cls.ids : IdGen = IdGen()
        cls.db : InMemDB[Book] = dict()
        # isbn indexing 
        cls.isbn_idx : InMemDB[Id] = dict()
        return super(BookModel,cls).__new__(cls)


    def append(
        self : Self ,
        title : str,
        author : str,
        year : int,
        isbn : str,
    ) -> Book : 

        id = self.isbn_idx.get(isbn , None )
        # isbn of a book must always be unique 
        if  id == None or self.db[id].deleted: # Don't Know for this Exception Case ;; Just Updating the Creating New Book and Updating the ISBN index 
            id = self.ids()
            new_book = Book(
                    id=id,
                    title=title,
                    author=author,
                    year=year,
                    isbn=isbn
                )
            self.db.update(
                {
                    id  : new_book 
                }
            )
            self.isbn_idx.update(
                {
                    isbn : id 
                }
            )
            return new_book
        
        return None
    
    def get(self : Self, id : Optional[Id | List[str]] = None ) -> Optional[Book | List[Optional[Book]]]:
        if id is None : 
            return list(filter(lambda x : not x.deleted , self.db.values()))
        
        if isinstance(id,int) : 
            r = self.db.get(id,None)
            if r != None :
                return None if r.deleted else r
            return None
        
        if isinstance(id,list) : 
            return [self.get(val) for val in id]
        
        return None 
    
    def remove(self : Self , id : Id  ) -> Optional[Book] : 
        """As Data is not usally deleted but marked Deleted"""
        if (res := self.db.get(id,None)) != None :
            res.delete()
            self.db.update({
                id : res
            })
            return res 
        return None 
    
    def update(self : Self , id : Id , changes : Dict ) -> Optional[Book] : 
        obj = self.get(id)  
        if obj == None : 
            return None
        
        values = {**obj.model_dump()}
        values.update(changes)
        updated_book = Book(**values)
        self.db.update(
            {
                id : updated_book
            }
        )
        if (isbn := changes.get("isbn")) != None : 
            self.isbn_idx.pop(obj.isbn) # This Should be ok ; as generally in database this is just an update 
            self.isbn_idx.update(
                {isbn : id}
            )
        return updated_book

    def __str__(self : Self ) -> str :
        return pformat(self.db)
 