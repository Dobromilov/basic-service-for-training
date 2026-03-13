import pytest
from pathlib import Path
import importlib.util

ROOT = Path(__file__).resolve().parents[1]
APP_PATH = ROOT / 'client' / 'client.py'

def _load():
    spec = importlib.util.spec_from_file_location('client_mod', APP_PATH)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod

def test_client_has_project_code():
    assert APP_PATH.exists(), "Файл client.py не найден"
    text = APP_PATH.read_text()
    assert "logs-s06" in text, "В файле client.py не найден код проекта logs-s06"

def test_client_methods():
    mod = _load()
    assert hasattr(mod, 'get_logs'), "Метод get_logs не найден"
    assert hasattr(mod, 'create_log'), "Метод create_log не найден"