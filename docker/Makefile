COMPOSE=docker compose

# ======================
# Kafka Stack
# ======================
kafka-up:
	@echo "🚀 Starting Kafka (broker + akhq)..."
	rm -rf kafka
	mkdir -p kafka 
	chmod 777 kafka 
	$(COMPOSE) -f kafka.docker-compose.yml up --force-recreate -d --build 

kafka-down:
	@echo "🛑 Stopping Kafka..."
	$(COMPOSE) -f kafka.docker-compose.yml down

kafka-ps:
	@echo "📋 Kafka containers status:"
	$(COMPOSE) -f kafka.docker-compose.yml ps -a

# ======================
# Monitoring Stack
# ======================
monitoring-up:
	@echo "🚀 Starting Monitoring (Prometheus + Grafana + JMX Exporter)..."
	$(COMPOSE) -f monitoring.docker-compose.yml up --force-recreate -d --build 

monitoring-down:
	@echo "🛑 Stopping Monitoring..."
	$(COMPOSE) -f monitoring.docker-compose.yml down

monitoring-ps:
	@echo "📋 Monitoring containers status:"
	$(COMPOSE) -f monitoring.docker-compose.yml ps -a

