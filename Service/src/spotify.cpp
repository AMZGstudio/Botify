#include <iostream>
#include <string>
#include <cstdlib>
#include <fstream>
#include <sstream>

// TODO: find a way to get the access token from the secret and id in the .env file

std::string getEnvVar(std::string const& key)
{
    std::string value, line;
    std::ifstream file(".env");

    while (std::getline(file, line))
    {
        std::istringstream lineStream(line);
        std::string keyFromFile;
        if (std::getline(lineStream, keyFromFile, '='))
        {
            std::string valueFromFile;
            if (keyFromFile == key && std::getline(lineStream, valueFromFile))
            {
                value = valueFromFile;
            }
        }
    }

    return value;
}

std::string getCurrentSong(const std::string& accessToken) {
    std::string command = "curl -H \"Authorization: Bearer " + accessToken + "\" https://api.spotify.com/v1/me/player/currently-playing";
    system(command.c_str());
    return "";
}
/*
int main() {
    std::string accessToken = getEnvVar("spotifyAccessToken");
    getCurrentSong(accessToken);
    return 0;
}
*/