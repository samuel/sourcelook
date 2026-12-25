-module(sample).
-export([main/0]).

%% Multiply a number by itself.
square(N) -> N * N.

main() ->
    [io:format("Square of ~p is ~p~n", [I, square(I)]) || I <- lists:seq(1, 5)],
    ok.
