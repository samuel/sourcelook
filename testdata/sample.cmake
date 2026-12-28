# Find the library and add a target for it.
function(add_sample name)
  find_path(SAMPLE_INCLUDE_DIR sample.h HINTS "${CMAKE_PREFIX_PATH}/include")
  if(NOT SAMPLE_INCLUDE_DIR)
    message(FATAL_ERROR "sample.h not found")
  endif()
  add_library(${name} STATIC ${ARGN})
  target_include_directories(${name} PUBLIC ${SAMPLE_INCLUDE_DIR})
endfunction()
