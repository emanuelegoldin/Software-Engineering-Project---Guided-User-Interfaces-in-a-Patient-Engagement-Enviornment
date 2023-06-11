import HintForm from '../../components/Hint/HintForm';
import {createHintEndpoint} from "../../structures/Endpoints";

function CreateHint() {

    return (
        <div>
            <HintForm startElement={""} url={""} onSubmitEndpoint={createHintEndpoint} title={"Create Hint"} canEditId={true}/>
        </div>
    );
}

export default CreateHint;