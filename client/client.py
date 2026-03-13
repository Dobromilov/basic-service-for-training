import requests

PROJECT_CODE = "logs-s06"
BASE_URL = "http://localhost:8219/api/v1/logs"

def get_logs():
    """Получает список всех логов через GET"""
    response = requests.get(BASE_URL)
    return response.json()

def create_log(name, level):
    """Создает лог через POST"""
    data = {"name": name, "level": level}
    response = requests.post(BASE_URL, json=data)
    return response.json()
