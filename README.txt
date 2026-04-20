=========== GIT COMMAND ===================================
echo "# orders-api" >> README.md
git init
git add README.md
git commit -m "first commit"
git status
git branch -M main
git remote add origin https://github.com/muhammadirfanmubasyir-sys/orders-api.git
git push -u origin main
===========================================================
go mod init github.com/muhammadirfanmubasyir-sys/orders-api

go build main.go
go run main.go

go get -u github.com/go-chi/chi/v5

go get github.com/redis/go-redis/v9

go get github.com/google/uuid
========== RUN REDIS FROM DOCKER !! ===============

docker run -p 6379:6379 redis:latest
docker run -d --name my-redis -p 6379:6379 redis

docker exec -it my-redis sh
# redis-cliredis
127.0.0.1:6379> ping
PONG
127.0.0.1:6379> keys *
1) "order:14619708727295842728"
2) "orders"
127.0.0.1:6379> TYPE orders
set
127.0.0.1:6379> TYPE "order:14619708727295842728"
string
127.0.0.1:6379> GET "order:14619708727295842728"
"{\"order_id\":14619708727295842728,\"customer_id\":\"e6ba0c21-c799-40d5-ae43-41491a2b8ca5\",\"line_items\":[{\"item_id\":\"282d4687-8005-46e2-99b5-c7d34f134ec6\",\"quantity\":5,\"price\":3000}],\"created_at\":\"2026-02-03T06:48:19.1112083Z\",\"shipped_at\":null,\"completed_id\":null}"

127.0.0.1:6379> SMEMBERS "orders"
1) "order:14619708727295842728"

127.0.0.1:6379> SCARD "orders"
(integer) 1
=======================================================
D:\PROJECTS\golang>curl localhost:3000/hello
BISMILLAH!

D:\PROJECTS\golang>curl -X POST localhost:3000/hello -v
 
< HTTP/1.1 405 Method Not Allowed
< Allow: GET
 
=========================================================
PYTHON 3 (scripts)

pip install requests
