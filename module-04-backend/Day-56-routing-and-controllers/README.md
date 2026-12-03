# Addis Eats API — Day 55

## Project Overview

This project is a REST API for the Addis Eats food delivery application.
It is being developed step by step using Go.

## API Endpoints

Method          Endpoint          Description                       Success Status 

GET              `/health`     Check whether the API is running         200 OK 
GET              `/menu`       Retrieve all menu dishes                 200 OK 
GET              `/menu/{id}`  Retrieve one dish by ID                  200 OK 
POST             `/orders`     Place an order and calculate its total   201 Created 

## How to Run

Run the API from this project directory:

bash
go run ./cmd/api