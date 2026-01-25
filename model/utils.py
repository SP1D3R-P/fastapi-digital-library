

import pydantic

class IdGen( pydantic.BaseModel) : 
    ... 
    start : int = 0 # not acc start ; before start 
    def __call__(self):
        self.start = self.start + 1
        return self.start # this way Id is always start from 1 not 0  


class Singleton(type):
    _instances = {}
    def __call__(cls, *args, **kwargs):
        if cls not in cls._instances:
            cls._instances[cls] = super(Singleton, cls).__call__(*args, **kwargs)
        return cls._instances[cls]