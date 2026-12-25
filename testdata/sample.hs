module Main where

-- | Multiply a number by itself.
square :: Int -> Int
square n = n * n

main :: IO ()
main = mapM_ line [1 .. 5]
  where
    line i = putStrLn ("Square of " ++ show i ++ " is " ++ show (square i))
