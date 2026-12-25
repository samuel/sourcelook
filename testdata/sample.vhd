-- Registered square of an input.
library ieee;
use ieee.std_logic_1164.all;
use ieee.numeric_std.all;

entity square is
  port (
    clk : in  std_logic;
    n   : in  unsigned(7 downto 0);
    q   : out unsigned(15 downto 0)
  );
end entity;

architecture rtl of square is
begin
  process (clk)
  begin
    if rising_edge(clk) then
      q <= n * n;
    end if;
  end process;
end architecture;
