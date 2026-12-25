// Registered square of an input.
module square #(parameter int W = 8) (
    input  logic           clk,
    input  logic [W-1:0]   n,
    output logic [2*W-1:0] q
);
    always_ff @(posedge clk)
        q <= n * n;
endmodule
