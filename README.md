# go-service

Прием метрик, rolling average (окно 50), детекция аномалий по z-score (> 2), кэш в Redis, метрики Prometheus.

## API
- POST /analyze - принять метрику {"timestamp":1,"cpu":50,"rps":500}
- GET /analyze - последний результат
- GET /analyze/anomalies - последние 100 аномалий
- GET /metrics - метрики Prometheus
- GET /health

## Тесты
    go mod tidy
    go test -v ./...

## Запуск в Minikube
    minikube start --cpus=4 --memory=6g
    minikube addons enable ingress
    minikube addons enable metrics-server
    minikube image build -t go-service:v1 .
    kubectl apply -f k8s/redis.yaml -f k8s/app.yaml
    kubectl get pods,hpa,ingress

## Prometheus и Grafana
    helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
    helm repo add grafana https://grafana.github.io/helm-charts
    helm repo update
    helm install prometheus prometheus-community/prometheus -f k8s/prometheus-values.yaml
    helm install grafana grafana/grafana
    kubectl get secret grafana -o jsonpath="{.data.admin-password}" | base64 -d
    kubectl port-forward svc/grafana 3000:80

Data source в Grafana: http://prometheus-server
Дашборды: Dashboards -> New -> Import, файлы из папки grafana/.

Алерты:

    kubectl port-forward svc/prometheus-server 9090:80

## Нагрузка
Идти через Ingress: port-forward на Service направляет весь трафик в один под.

    pip install locust
    locust -f loadtest/locustfile.py --headless -u 500 -r 50 -t 5m --processes -1 --host http://$(minikube ip)
    kubectl get hpa -w

Для 1000 RPS: -u 1000.
На macOS и Windows с драйвером docker: запустить `minikube tunnel` и использовать --host http://127.0.0.1

## Профилирование
    kubectl port-forward deploy/go-service 6060:6060
    go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
