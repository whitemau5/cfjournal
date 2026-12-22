cmake_minimum_required(VERSION 3.25)

project(cfjournal VERSION 1.0.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 26)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

add_executable(cfj
    src/main.cpp
    src/commands.cpp
)

target_include_directories(cfj PRIVATE include)

target_compile_options(cfj PRIVATE
    -Wall
    -Wextra
    -Wpedantic
)