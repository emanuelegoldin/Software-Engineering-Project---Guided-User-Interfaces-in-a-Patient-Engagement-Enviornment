import { Workflow } from "../Workflow";
import { Hint } from "./Hint/Hint";

export type Entity = Workflow | Hint;

export interface EntitiesProps {
    entities: Entity[];
};

export interface AllDocumentsProps {
    workflows: Workflow[];
    hints: Hint[];
};