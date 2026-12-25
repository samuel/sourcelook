       IDENTIFICATION DIVISION.
       PROGRAM-ID. SAMPLE.
      * Print the first squares.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 I       PIC 9 VALUE 1.
       01 SQUARE  PIC 99.
       PROCEDURE DIVISION.
           PERFORM VARYING I FROM 1 BY 1 UNTIL I > 5
               COMPUTE SQUARE = I * I
               DISPLAY "Square of " I " is " SQUARE
           END-PERFORM.
           STOP RUN.
