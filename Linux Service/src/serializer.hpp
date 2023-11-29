#pragma once

#include "../lib/nlohmann/json.hpp"
#include <vector>

enum RequestType { Action, Query, Trigger, RegisterService, SignInService };
enum ResponseType { ActionRespose, QueryResponse, TriggerResponse, RegisterServiceResponse };

/*
struct Request
{
    RequestType type;
    const nlohmann::json message;
};

struct Response
{
    ResponseType type;
    const nlohmann::json message;
};
*/

// this is a static class that can serialize different requests
class SerializationManager
{
public:
    //static std::vector<uint8_t> serialize(Request request);
    //static Response deserialize(std::vector<uint8_t>& bytes);

    static nlohmann::json to_json(const std::vector<uint8_t>& bytes);
    static std::vector<uint8_t> to_bytes(const nlohmann::json json);

    static int get_message_size(const std::vector<uint8_t> &four_bytes);
};