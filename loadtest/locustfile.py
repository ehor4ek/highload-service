import random
import time

from locust import HttpUser, constant, task


class MetricsUser(HttpUser):
    wait_time = constant(1)

    @task(9)
    def send(self):
        rps = random.gauss(500, 25)
        if random.random() < 0.01:
            rps *= 2
        self.client.post("/analyze", json={
            "timestamp": int(time.time()),
            "cpu": min(100, max(0, random.gauss(50, 5))),
            "rps": max(0, rps),
        })

    @task(1)
    def read(self):
        self.client.get("/analyze")
