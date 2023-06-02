export type HintElement = {
    "element-selector": string;
    title: { [key: string]: string };
    description: { [key: string]: string };
    position: HintPosition;
}

export enum HintPosition {
    TopMiddle = "top-middle",
    TopLeft = "top-left",
    TopRight = "top-right",
    BottomMiddle = "bottom-middle",
    BottomLeft = "bottom-left",
    BottomRight = "bottom-right",
    MiddleMiddle = "middle-middle",
    MiddleLeft = "middle-left",
    MiddleRight = "middle-right",
}
