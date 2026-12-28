%% Records that the modules share.
-ifndef(SAMPLE_HRL).
-define(SAMPLE_HRL, true).
-define(TIMEOUT, 5000).

-record(user, {id :: integer(), name = "none" :: string()}).

-endif.
