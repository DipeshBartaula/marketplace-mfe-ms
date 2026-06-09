FROM python:3.14-slim

WORKDIR /app

# Install dependencies
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy application code
COPY . .

# Ensure the entrypoint script is executable
RUN chmod +x /app/docker-entrypoint.sh

# Expose port
EXPOSE 8000

# Set entrypoint to run seeding script before starting the server
ENTRYPOINT ["/app/docker-entrypoint.sh"]

# Command to run the application (this gets passed to the entrypoint's exec "$@")
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
