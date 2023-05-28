import React from 'react';
import EditHint from '../../components/Hint/EditHint';
import { useLocation, useNavigate } from 'react-router-dom';
import { Id } from '../../structures/Entities';

const EditHintPage = () => {
    const location = useLocation();
    const id: Id = location.state.elementId;
    return <EditHint id={id}/>;
};

export default EditHintPage;
