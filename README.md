### Setup and Running
To run the project with a single command, follow these steps:

1. **Configure Environment:**  
   Create a `.env` file by copying the contents of `.env.example` and editing the values as needed.

2. **Set Permissions:**  
   ```bash
   chmod +x execute.sh
   ```

3. **Start Application:**  
   (Requires Docker Compose)
   ```bash
   ./execute.sh
   ```

---

### API Endpoints

#### Create New Message
```bash
curl --request POST \
  --url http://localhost:8080/v1/messages \
  --header 'content-type: application/json' \
  --data '{
  "message": "Hello world!"
}'
```

#### Get Messages (Pagination)
```bash
curl --request GET \
  --url 'http://localhost:8080/v1/messages?limit=10&offset=0'
```

#### Real-time Updates (SSE)
To receive new messages via HTTP streaming, use the following endpoint:
```bash
http://localhost:8080/v1/messages/sse
```