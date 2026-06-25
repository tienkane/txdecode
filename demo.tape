# VHS tape — render with: vhs demo.tape  (produces demo.gif)
# Beats 2 & 3 fetch real transactions over a public RPC; set ETHERSCAN_API_KEY in
# the environment for verified-ABI parameter names (optional).

Output demo.gif

Set Shell "bash"
Set FontSize 14
Set Width 1400
Set Height 840
Set Theme "Catppuccin Mocha"
Set TypingSpeed 20ms
Set Padding 20

# 1) Unlimited token approval — raw calldata, zero config
Type "txdecode --calldata 0x095ea7b30000000000000000000000001111111254eeb25477b68fb85ed929f73a960582ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
Sleep 400ms
Enter
Sleep 2500ms
Ctrl+L
Sleep 300ms

# 2) A real transaction: setApprovalForAll grants control of ALL your NFTs
Type "txdecode 0xdef9f94227b81ffa87d0b9e264ece58b1f7923711cba14c41f842466697ca118"
Sleep 400ms
Enter
Sleep 3500ms
Ctrl+L
Sleep 300ms

# 3) A real Uniswap multicall, decoded as a tree with named struct args
Type "txdecode 0xb5159827c2b32bb522bf9fcf07444847ae5a9ca6f60896f477b8f1f1aa20ae4a"
Sleep 400ms
Enter
Sleep 4500ms
