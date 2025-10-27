# Kafka Observability

A simple observability and monitoring setup for Kafka and Golang applications using **Prometheus**, **Grafana**, and **Telegram** for alerting.

## Overview

The implementation is based on concepts presented in my article:  
[Golang x Kafka – Observability, Monitoring & Alerting with Prometheus, Grafana & Telegram](https://andriantriputra.medium.com/golang-x-kafka-7-observability-monitoring-alerting-with-prometheus-grafana-telegram-9c3e98203f16)

## Features

- Collect metrics from Go and Kafka  
- Monitor consumer lag and throughput  
- Visualize metrics in Grafana dashboards  
- Send alerts via Telegram  
- Simple Docker-based setup  

## Stack

- **Golang** → application and metrics exporter  
- **Kafka** → message broker  
- **Prometheus** → metrics collection  
- **Grafana** → dashboard visualization  
- **Telegram** → alert notifications  
- **Docker Compose** → local deployment  

## Getting Started

### Prerequisites
- Docker & Docker Compose  
- Go (>= 1.20)  
- Telegram Bot token and chat ID (for alerting)  

### Deploy
Please read this article for full setup instructions:  
[Medium: Golang x Kafka – Observability, Monitoring & Alerting](https://andriantriputra.medium.com/golang-x-kafka-7-observability-monitoring-alerting-with-prometheus-grafana-telegram-9c3e98203f16)  

## Customization
- Add more application metrics via Prometheus client in Go  
- Customize Grafana dashboards  
- Adjust alert thresholds and channels (e.g., Slack, Email)  

## 📄 License

This project is licensed under the **Apache License 2.0**.  
See the LICENSE file for details.
