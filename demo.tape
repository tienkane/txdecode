# VHS tape — render with: vhs demo.tape  (produces demo.gif)

Output demo.gif

Set Shell "bash"
Set FontSize 17
Set Width 1200
Set Height 760
Set Theme "Catppuccin Mocha"
Set TypingSpeed 55ms
Set Padding 22

# Decode raw calldata — an unlimited approval (zero config, no key)
Type "txdecode --calldata 0x095ea7b30000000000000000000000001111111254eeb25477b68fb85ed929f73a960582ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
Sleep 600ms
Enter
Sleep 3s

# setApprovalForAll(operator, true) — grants control of all your NFTs
Type "txdecode --calldata 0xa22cb465000000000000000000000000abc0000000000000000000000000000000000def0000000000000000000000000000000000000000000000000000000000000001"
Sleep 600ms
Enter
Sleep 3s

# Decode a real transaction by hash
Type "txdecode 0x2f1c... --chain ethereum"
Sleep 600ms
Enter
Sleep 3s
