import HintForm from '../../components/Hint/HintForm';
import {createHintEndpoint} from "../../structures/Endpoints";
import {Helmet} from "react-helmet";

function CreateHint() {

    return (
        <>
            <Helmet>
                <title>Guidance Generation | Create Hint</title>
            </Helmet>
            <HintForm startElement={""} url={""} onSubmitEndpoint={createHintEndpoint} title={"Create Hint"} canEditId={true}/>
        </>
    );
}

export default CreateHint;
