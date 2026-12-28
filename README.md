# go-service

Сервис на Go для потоковых метрик: rolling average (окно 50), поиск аномалий по z-score (порог 2), кэш в Redis, метрики Prometheus.

## Архитектура

    Клиент -> Ingress (NGINX) -> Service -> поды go-service (HPA 2-5) -> Redis

Внутри пода: HTTP -> канал -> аналитика -> канал -> запись в Redis.

## API

| Метод и путь | Назначение |
|---|---|
| POST /analyze | принять метрику, ответ 202 |
| GET /analyze | последний результат, заголовок X-Cache: HIT или MISS |
| GET /analyze/anomalies | последние 100 аномалий |
| GET /metrics | метрики Prometheus |
| GET /health | проверка живости |

## Нужно

Windows PowerShell, Go 1.22+, Docker Desktop, Minikube, kubectl, Helm.

## Локальный запуск

    docker run -d --name redis -p 6379:6379 redis:7-alpine
    go mod tidy
    go run .

## Тесты

    go test -v ./...

Результат на синтетических данных: точность прогноза 95,8%, ложные срабатывания 4,3%, найдено 100% всплесков.

## Демонстрация функций

Сервис слушает localhost:8080 (go run . или port-forward). Демонстрация для Windows:

    1..30 | ForEach-Object {
      $rps = Get-Random -Min 480 -Max 520
      $body = '{\"cpu\":50,\"rps\":' + $rps + '}'
      curl.exe -s -X POST http://localhost:8080/analyze -d $body
    }
    curl.exe -i -X POST http://localhost:8080/analyze -d '{\"cpu\":50,\"rps\":5000}'
    
    curl.exe -i http://localhost:8080/analyze
    curl.exe http://localhost:8080/analyze/anomalies
    curl.exe -s http://localhost:8080/metrics | findstr app_

## Образ

    docker build -t <логин>/go-service:1.0 . # создание
    docker push <логин>/go-service:1.0 # загрузка в DockerHub 

Это имя указывается в поле image в k8s/go-deployment.yaml. После изменения кода нужен новый тег.

## Кластер

    minikube start -p highload --cpus=6 --memory=6g
    minikube addons enable ingress -p highload
    minikube addons enable metrics-server -p highload

## Развертывание

    kubectl apply -f k8s/redis-deployment.yaml
    kubectl apply -f k8s/redis-service.yaml
    kubectl apply -f k8s/go-deployment.yaml
    kubectl apply -f k8s/go-service.yaml
    kubectl apply -f k8s/go-ingress.yaml
    kubectl apply -f k8s/go-hpa.yaml
    kubectl get pods,svc,ingress,hpa

Redis развернут своим манифестом: репозиторий Helm-чартов Bitnami вернул 403.

В отдельном окне:

    minikube tunnel -p highload
    curl.exe -i http://127.0.0.1/analyze

## Мониторинг

    helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
    helm repo add grafana https://grafana.github.io/helm-charts
    helm repo update
    helm upgrade --install prometheus prometheus-community/prometheus -n monitoring --create-namespace -f k8s/prometheus.yaml
    helm upgrade --install grafana grafana/grafana -n monitoring --create-namespace -f k8s/grafana.yaml
    kubectl apply -f k8s/monitoring-ingress.yaml

Grafana: http://127.0.0.1/ (при запущенном minikube tunnel), логин admin. Пароль из yaml-конфига.

Data source Prometheus добавляется автоматически из k8s/grafana.yaml: http://prometheus-server.monitoring.svc.cluster.local

## Проверка HPA: load1 и load2

Поды внутри кластера в цикле шлют GET /analyze. Каждую команду запускать в своем окне:

    kubectl run load1 --rm -i --tty --image=busybox:1.36 --restart=Never -- /bin/sh -c "while true; do wget -q -O- http://go-service/analyze; done"
    kubectl run load2 --rm -i --tty --image=busybox:1.36 --restart=Never -- /bin/sh -c "while true; do wget -q -O- http://go-service/analyze; done"

В других окнах:

    kubectl get hpa -w
    kubectl get pods -w

При CPU выше 70% число реплик растет. Остановка: Ctrl+C в окнах или

    kubectl delete pod load1 load2

Этот тест создает только нагрузку на чтение: новых метрик и аномалий он не добавляет.

## Нагрузочное тестирование Locust

Нужно перенести loadtest/locustfile.py, задающий параметры запросов к сервису, на ноду Minikube в /root/locustfile.py

Запуск нагрузочного тестирования на ноде Minikube (в контейнере Minikube):

    docker exec -it highload /bin/bash
    for i in {1..4}; do (locust -f /root/locustfile.py --worker --master-host=127.0.0.1&); done
    locust -f /root/locustfile.py --headless --master --expect-workers=4 --host "http:/$(echo '/127.0.0.1')" --users 1050 --spawn-rate 50 --run-time 10m

В другом окне для проверки масштабирования:

    kubectl get hpa -w

## Ограничения

- Окно аналитики хранится в памяти каждого пода, прогнозы подов различаются.
- В Redis лежит результат пода, записавшего последним; ключ живет 1 минуту.
- После крупного выброса детектор менее чувствителен, пока выброс в окне.
- При пороге 2 сигмы под нагрузкой алерт срабатывает и на обычных данных.
