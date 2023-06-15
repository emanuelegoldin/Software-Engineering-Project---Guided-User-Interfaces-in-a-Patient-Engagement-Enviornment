export type Step = {
    "on-change": string;
    "element-selector": string;
    title: {
        [key: string]: string;
    };
    description: {
        [key: string]: string;
    };
    position: string;
    step: number;
};
