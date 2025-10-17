import zmq
import time
import random
import os

# ===============================================================
# ZeroMQ Publisher untuk mengirim data sensor dummy secara periodik
# Dapat dijalankan di dua mode:
#  - MODE=local  -> untuk uji di laptop tanpa Docker
#  - MODE=docker -> untuk uji dalam container (via Docker Compose)
# ===============================================================

# Baca environment variable MODE (default: local)
MODE = os.getenv("MODE", "local").lower()

# Inisialisasi context ZeroMQ
context = zmq.Context()

# Buat socket bertipe PUB (Publisher)
socket = context.socket(zmq.PUB)

# Tentukan alamat bind tergantung mode
if MODE == "local":
    bind_addr = "tcp://*:12345"             # untuk testing lokal
else:
    bind_addr = "tcp://*:12345"             # untuk container Docker

# Binding socket agar bisa menerima koneksi subscriber
socket.bind(bind_addr)
print(f"[Publisher] Running in {MODE.upper()} mode, binding at {bind_addr}")

time.sleep(2)  # beri waktu 2 detik supaya subscriber sempat connect

# Main loop
while True:
    # Generate data sensor dummy
    temperature = round(random.uniform(25.0, 32.0), 2)
    humidity = round(random.uniform(60.0, 85.0), 2)

    # Format pesan dengan topik "SENSOR"
    message = f"SENSOR TEMP={temperature}C HUM={humidity}%"

    # Kirim pesan ke semua subscriber
    socket.send(message.encode())

    # Tampilkan log di terminal (monitoring)
    print("[SENT]", message)

    # Kirim setiap 1 menit (60 detik)
    time.sleep(60)
