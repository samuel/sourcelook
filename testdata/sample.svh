`ifndef SAMPLE_PKG_SVH
`define SAMPLE_PKG_SVH

// Types that the modules share.
typedef enum logic [1:0] {
  IDLE = 2'b00,
  BUSY = 2'b01
} state_t;

class packet extends uvm_object;
  rand bit [7:0] data;
  constraint small_c { data < 8'h80; }
endclass

`endif
