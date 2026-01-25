

.PHONY : build run run_reload

all : run_reload

run : 
	uv run uvicorn main:app 

run_reload : 
	uv run uvicorn main:app --reload

build : 
	pip install uv 
	uv sync 