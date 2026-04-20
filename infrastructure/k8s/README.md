# Kubernetes Manifests

Манифесты для разворачивания MusicStore в Kubernetes-кластере.

На **этапе 0** — заготовка, полные манифесты пишутся в **этапе 5**.

## Планируемая структура

```
k8s/
├── kustomization.yaml
├── namespace.yaml
├── configmap.yaml
├── secret.yaml              # шаблон, настоящие секреты через sealed-secrets
│
├── postgres/
│   ├── statefulset.yaml
│   ├── service.yaml
│   └── pvc.yaml
├── redis/
├── elasticsearch/
├── rabbitmq/
├── minio/
│
├── auth-service/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── hpa.yaml
├── catalog-service/
├── cart-service/
├── order-service/
├── payment-service/
├── review-service/
├── notification-service/
├── analytics-service/
│
├── nginx/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── ingress.yaml
└── monitoring/
    ├── prometheus.yaml
    └── grafana.yaml
```

## Проверка манифестов

```bash
# без реального кластера — только валидация
kubectl apply -k infrastructure/k8s/ --dry-run=client

# с локальным minikube
minikube start --memory=8192 --cpus=4
kubectl apply -k infrastructure/k8s/
kubectl get pods -n musicstore
```

## Требования к ресурсам (по ПР 7, НФТ 4.1 — до 5000 одновременных пользователей)

| Сервис | Min Replicas | Max (HPA) | Memory | CPU |
|---|---|---|---|---|
| auth-service | 2 | 6 | 128Mi | 100m |
| catalog-service | 2 | 8 | 256Mi | 200m |
| cart-service | 2 | 6 | 128Mi | 100m |
| order-service | 2 | 6 | 192Mi | 150m |
| payment-service | 2 | 4 | 128Mi | 100m |
| review-service | 1 | 3 | 128Mi | 100m |
| notification-service | 1 | 2 | 128Mi | 100m |
| analytics-service | 1 | 2 | 256Mi | 200m |
| postgres | 1 | — | 1Gi | 500m |
| redis | 1 | — | 256Mi | 100m |
| elasticsearch | 1 | — | 1Gi | 500m |
| rabbitmq | 1 | — | 512Mi | 200m |
| minio | 1 | — | 256Mi | 100m |
