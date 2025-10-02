up:
	docker compose up -d

down:
	docker compose down

clean:
	docker compose down -v

logs-db:
	docker compose logs -f db

logs-kafka:
	docker compose logs -f kafka

psql:
	docker exec -it ordersrv-db psql -U app -d ordersrv

migrate:
	docker exec -i ordersrv-db psql -U app -d ordersrv -f /migrations/001_init.sql

seed:
	docker exec -i ordersrv-db psql -U app -d ordersrv -f /migrations/090_seed.sql

status:
	docker exec -it ordersrv-db psql -U app -d ordersrv -c "SELECT count(*) AS orders FROM orders;"
