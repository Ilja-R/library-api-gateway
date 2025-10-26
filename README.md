# library-api-gateway

This is a simple API gateway for a library system. It routes requests to microservices - auth, library.
It also includes a health check endpoint to monitor the status of the gateway.

## Endpoints
- `/health`: Returns the health status of the API gateway.
- `/auth`: Routes to the authentication microservice.
- `/api/library`: Routes to the library microservice.

## Verifying the Health Endpoint

After starting the API gateway, you can verify that the health endpoint is working correctly by sending a GET request
to the `/health` endpoint. You can use `curl` or any API testing tool like Postman.
Here is an example using `curl`:
```bash
curl --location 'http://localhost:8283/health'
```