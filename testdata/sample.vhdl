library ieee;
use ieee.std_logic_1164.all;

-- A register with a synchronous reset.
entity reg is
  port (
    clk, rst : in  std_logic;
    d        : in  std_logic_vector(7 downto 0);
    q        : out std_logic_vector(7 downto 0)
  );
end entity;

architecture rtl of reg is
begin
  process (clk)
  begin
    if rising_edge(clk) then
      q <= (others => '0') when rst = '1' else d;
    end if;
  end process;
end architecture;
