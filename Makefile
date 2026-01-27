

.PHONY : build run run_reload

all : run_reload

run : 
	cd backend ;uv run uvicorn main:app 

run_reload : 
	cd backend ;uv run uvicorn main:app --reload

build : 
	pip install uv 
	uv sync 