import HintForm from './HintForm';
import {useHint} from "../../components/Hint/Hint";

function EditHint() {
    const {
        hint
    } = useHint(null, "/group/patient-portal/health-record", "#guidanceStart");
    if (hint === null) {
        return <div>Loading...</div>;
    }

    return (
        <div>
            <h1>Edit Hint</h1>
            <HintForm/>
        </div>
    );
}

export default EditHint;