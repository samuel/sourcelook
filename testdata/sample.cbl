       IDENTIFICATION DIVISION.
       PROGRAM-ID. COUNTER.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01  WS-COUNT        PIC 9(3) VALUE 0.
       PROCEDURE DIVISION.
      * Count to ten.
           PERFORM 10 TIMES
               ADD 1 TO WS-COUNT
           END-PERFORM.
           DISPLAY "COUNT: " WS-COUNT.
           STOP RUN.
