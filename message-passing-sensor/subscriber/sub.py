import zmq
import os

# ===============================================================
# ZeroMQ Subscriber untuk menerima data sensor dummy
# - listen pesan bertopik "SENSOR"
# - Dapat dijalankan di dua mode:
#    • MODE=local  -> konek ke publisher di localhost
#    • MODE=docker -> konek ke publisher dalam jaringan container
# ===============================================================

# Baca environment variable MODE (default ke "local")
MODE = os.getenv("MODE", "local").lower()

# Inisialisasi context ZeroMQ
context = zmq.Context()

# Buat socket bertipe SUB (Subscriber)
socket = context.socket(zmq.SUB)

# Tentukan alamat koneksi tergantung mode
if MODE == "local":
    connect_addr = "tcp://127.0.0.1:12345"      # untuk uji lokal
else:
    connect_addr = "tcp://sensor-publisher:12345"  # untuk Docker Compose
12345
# Koneksikan subscriber ke alamat publisher
socket.connect(connect_addr)

# Set topik yang ingin didengarkan ("SENSOR")
socket.setsockopt(zmq.SUBSCRIBE, b"SENSOR")

print(f"[Subscriber] Running in {MODE.upper()} mode, connecting to {connect_addr}")
print("[Subscriber] Waiting for sensor data...")

# Main loop
while True:
    # Terima pesan dari publisher
    message = socket.recv().decode()

    # Tampilkan pesan yang diterima
    print("[RECEIVED]", message)
