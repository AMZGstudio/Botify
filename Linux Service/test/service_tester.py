import socket
import json

verbose = False

def serialize_msg(msg: str):
    len_in_bytes = int.to_bytes(len(msg), length=4, byteorder="big")
    data_in_bytes = msg.encode()

    msg_serialized = len_in_bytes + data_in_bytes
    return msg_serialized


def deserialize_msg(msg):
    msg_len = int.from_bytes(msg[1:4], byteorder='big')
    data = msg[4:].decode()

    return data

def save_available_actions(file_name, array):
    with open(file_name, 'w') as file:
        for item in array:
            file.write(f"{item}\n")

def read_available_actions(file_name):
    with open(file_name, 'r') as file:
        content = file.readlines()
        content = [line.strip() for line in content]
    return content

def main():
    # Create a socket object
    server_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)

    # Bind the socket to a specific port
    server_socket.bind(('127.0.0.1', 9090))  # Use '0.0.0.0' to listen on all available interfaces

    # Listen for incoming connections
    server_socket.listen(5)  # Number of connections the server can have in the queue

    if (verbose): print("Server is listening on port 9090")

    
    while True:
        # Accept incoming connections
        client_socket, client_address = server_socket.accept()

        if (verbose): print(f"Connection from {client_address} has been established!")
        else: print("Service connected!")

        try:
            while True:
                # receive a packet
                request = client_socket.recv(1024)
                data = deserialize_msg(request)
                if (verbose): print("Received packet:", data)
                data = json.loads(data)
                
                if (verbose): print("code:", data['code'])
                if (int(data['code']) == 3): # code for registering service
                    if (verbose): print("username:", data['data']['user'])
                    if (verbose): print("password:", data['data']['pass'])
                    if (verbose): print("service_name:", data['data']['service_name'])
                    if (verbose): print("available actions:", data['data']['available_actions'])
                    
                    available_actions = data['data']['available_actions']
                    save_available_actions('available_actions.txt', available_actions)

                    response = {'code': 3, "data": {"communication_id": "1234"}}
                    encoded = serialize_msg(json.dumps(response))
                    client_socket.send(encoded)

                if (int(data['code']) == 4): # code for registering service
                    if (verbose): print("communication_id:", data['data']['communication_id'])

                    if (verbose): print("From now on, now that we have a connection, and we know who it is, we can send it things.")
                    
                    while True:
                        print("1. Send action\n2. Send query\n3. exit\n")
                        value = int(input("Choice: "))

                        if (value == 1):
                            available_actions = read_available_actions('available_actions.txt')
                            print("These are the available actions:\n"+'\n'.join(available_actions)+"\n")
                            value = input("Enter name of action to trigger: ")
                            response = {'code': 0, 'data':{"action": value}}
                            encoded = serialize_msg(json.dumps(response))
                            client_socket.send(encoded)

                        if (value == 3):
                            client_socket.close()
                            server_socket.close()
                            return

        except Exception as e:
            print(e)
                    
        # Close the client socket
        client_socket.close()



if __name__ == '__main__':
    main()