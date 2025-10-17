# Base image
FROM python:3.11-slim

# Set timezone dan mode default
ENV TZ=Asia/Jakarta
ENV MODE=docker
ENV PYTHONUNBUFFERED=1 

# Install library ZeroMQ
RUN pip install pyzmq

# Set direktori kerja di dalam container
WORKDIR /app

# Salin file subscriber
COPY sub.py .

# Jalankan subscriber
CMD ["python", "sub.py"]
