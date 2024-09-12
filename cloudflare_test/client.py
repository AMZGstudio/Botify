import requests
import json

# URL of your server
url = 'http://botifyserver.online'
#url = 'http://127.0.0.1:9090'
# JSON data with test strings
data = {
    'string1': 'test_string_1',
    'string2': 'test_string_2',
    'string3': 'test_string_3',
}

# Sending POST request with JSON data
try:
    # Set the headers to indicate the type of content (JSON)
    headers = {'Content-Type': 'application/json'}
    
    # Send the POST request with the data
    response = requests.post(url, headers=headers, data=json.dumps(data))
    
    # Check for a successful request
    if response.status_code == 200:
        try:
            # Try to parse the response as JSON (only if the server sends JSON)
            print('Response from server:', response.json())
        except json.JSONDecodeError:
            # If the response is not JSON, print it as text
            print('Response from server:', response.text)
    else:
        print(f"Failed to connect. Status code: {response.status_code}")
except Exception as e:
    print(f"An error occurred: {e}")
