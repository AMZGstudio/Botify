import http.server
import socketserver
import json

class SecureHTTPRequestHandler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        print("Received get")
        # Only allow access to the root path "/"
        if self.path == '/':
            # Send a 200 OK response
            self.send_response(200)
            self.send_header('Content-type', 'text/plain')
            self.end_headers()

            # Response content
            self.wfile.write(b"Welcome to the secure server!")
        else:
            # Send a 404 Not Found response for any other path
            self.send_response(404)
            self.end_headers()

    def do_POST(self):
        print("Received post")
        # Get the length of the data
        content_length = int(self.headers['Content-Length'])
        
        # Read and decode the POST data
        post_data = self.rfile.read(content_length).decode('utf-8')
        
        # Convert data to JSON (if possible)
        try:
            data = json.loads(post_data)
            print("Received JSON data:", json.dumps(data, indent=2))
        except json.JSONDecodeError:
            print("Received data is not valid JSON")
            data = post_data
        
        # Send a 200 OK response
        self.send_response(200)
        self.send_header('Content-type', 'application/json')
        self.end_headers()

        # Send a simple response back to the client
        response = {"message": "Data received successfully!"}
        self.wfile.write(json.dumps(response).encode('utf-8'))

    def log_message(self, format, *args):
        # Disable logging of each request to avoid exposing information
        return

# Define the port and bind to localhost
PORT = 9090
Handler = SecureHTTPRequestHandler

# Create the server, binding to localhost on port 9090
with socketserver.TCPServer(("127.0.0.1", PORT), Handler) as httpd:
    print(f"Serving HTTP on localhost port {PORT}")
    httpd.serve_forever()
