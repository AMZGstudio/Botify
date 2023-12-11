import socket
import json

verbose = True

def serialize_msg(msg: str):
    len_in_bytes = int.to_bytes(len(msg), length=4, byteorder="little")
    data_in_bytes = msg.encode()

    msg_serialized = len_in_bytes + data_in_bytes
    return msg_serialized


def deserialize_msg(msg):
    msg_len = int.from_bytes(msg[:4], byteorder='little')
    data = msg[4:].decode()

    return data

def save_json_to_file(file_name, options):
    with open(file_name, 'w') as file:
        json_obj = json.dumps(options)
        file.write(json_obj)

def read_json_from_file(file_name):
    with open(file_name, 'r') as file:
        content = file.read()
        return json.loads(content)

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
                python_obj = json.loads(data)
                
                if (verbose): print("code:", python_obj['code'])
                if (int(python_obj['code']) == 3): # code for registering service
                    if (verbose): print("username:", python_obj['data']['user'])
                    if (verbose): print("password:", python_obj['data']['pass'])
                    if (verbose): print("service_name:", python_obj['data']['service_name'])
                    if (verbose): print("available actions:", python_obj['data']['available_actions'])
                    if (verbose): print("available queries:", python_obj['data']['available_queries'])

                    available_actions = python_obj['data']['available_actions']
                    available_queries = python_obj['data']['available_queries']

                    if (verbose): print(available_actions)
                    if (verbose): print(available_queries)

                    save_json_to_file('available_queries.json', available_queries)
                    save_json_to_file('available_actions.json', available_actions)

                    response = {'code': 3, "data": {"communication_id": "1234"}}
                    encoded = serialize_msg(json.dumps(response))
                    client_socket.send(encoded)

                if (int(python_obj['code']) == 4): # code for signing in service
                    if (verbose): print("communication_id:", python_obj['data']['communication_id'])

                    if (verbose): print("From now on, now that we have a connection, and we know who it is, we can send it things.")
                    
                    while True:
                        print("1. Send action\n2. Send query\n3. exit\n")
                        value = int(input("Choice: "))

                        if (value == 1):
                            available_actions = read_json_from_file('available_actions.json')
                            titles = []
                            for action in available_actions.keys():
                                titles.append(action)

                            print("These are the available actions:\n"+'\n'.join(titles)+"\n")
                            value = input("Enter name of action to trigger: ")

                            parameter_and_value = {}
                            for param in available_actions[value]["params"]:
                                param_value = input(f"Enter the value for the parameter ({param}): ")
                                parameter_and_value[param] = param_value

                            response = {'code': 0, 'data': {"action": value, "params": parameter_and_value}}
                            encoded = serialize_msg(json.dumps(response))
                            client_socket.send(encoded)

                        if (value == 2):
                            available_queries = read_json_from_file('available_queries.json')
                            titles = []
                            for action in available_queries.keys():
                                titles.append(action)

                            print("These are the available queries:\n"+'\n'.join(titles)+"\n")
                            value = input("Enter name of query to trigger: ")

                            parameter_and_value = {}
                            for param in available_queries[value]["params"]:
                                param_value = input(f"Enter the value for the parameter ({param}): ")
                                parameter_and_value[param] = param_value

                            response = {'code': 1, 'data': {"query": value, "params": parameter_and_value}}
                            encoded = serialize_msg(json.dumps(response))
                            client_socket.send(encoded)
                            client_response = client_socket.recv(1024)
                            client_response = deserialize_msg(client_response)
                            print("Response:", client_response)
                            
                        if (value == 3):
                            client_socket.close()
                            server_socket.close()
                            return
                # add code for triggre from the service
                if (int(python_obj['code']) == 5): # code for triggering from the service
                    # here we need to handle the trigger
                    # for now we just print the trigger
                    print("Trigger:", python_obj['data']['trigger'])
                    print("Params:", python_obj['data']['parameters'])

        except Exception as e:
            print(e)
                    
        # Close the client socket
        client_socket.close()



if __name__ == '__main__':
    main()