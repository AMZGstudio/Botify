CXX = g++
CXXFLAGS = -Wall -Wextra -std=c++17 -I "./lib/asio/include" -I "./lib/nlohmann" -I "./lib/websocketpp"
LDFLAGS = -L./lib
LIBS = -lws2_32 -lpdh -lgdi32

SRC_DIR = src
BUILD_DIR = build
TARGET = output

SRCS := $(wildcard $(SRC_DIR)/*.cpp)
OBJS := $(patsubst $(SRC_DIR)/%.cpp,$(BUILD_DIR)/%.o,$(SRCS))
DEPS := $(OBJS:.o=.d)

$(BUILD_DIR)/$(TARGET): $(OBJS)
	$(CXX) $(CXXFLAGS) $(LDFLAGS) $^ -o $@ $(LIBS)

$(BUILD_DIR)/%.o: $(SRC_DIR)/%.cpp
	$(CXX) $(CXXFLAGS) -MMD -MP -c $< -o $@


-include $(DEPS)

.PHONY: clean

clean:
	rm -rf $(BUILD_DIR)
