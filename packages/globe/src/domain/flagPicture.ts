// At most 768 x 512, between square and 2 wide by 1 high; stretch and focus are what flagFit.json says of a built flag.
export type FlagPicture = {url: string, width: number, height: number, stretch: boolean, focusX: number, focusY: number}
