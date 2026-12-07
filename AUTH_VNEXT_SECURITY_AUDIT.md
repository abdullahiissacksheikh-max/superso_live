

## Update 2026-12-07 (Hormuud and closing items)
Closed: contact-change password re-check throttled; OAuth start limited per IP; dashboard callback URL now reported by the server; secure default SMS caps (20/hour, 100/day, 1000/month) for projects without saved limits; Hormuud token cache bound to the exact credentials; GSM-7 extension characters counted twice when reserving credits; one-time codes and reset links withheld from message logs.
Hormuud: implemented from the official PDF (token, send, documented response codes). Every Hormuud send reserves prepaid credits first and is sent once; timeouts and unknown responses stay uncertain and are never resent.
Known limits: tariffs saved with a network tag are not used (pricing is by prefix only); Basic-auth credentials cannot be verified without sending; the Hormuud balance endpoint is listed in the API index but its contract is not documented, so it is not used; the mobile number format (digits without +) and refid handling need the first live send to confirm; Africa's Talking sandbox is selected by the reserved username "sandbox".
