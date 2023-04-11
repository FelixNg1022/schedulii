import type { ReactElement } from "react";
import GroupForm from "../components/GroupForm";
import Layout from "./Layout";

const CreateGroupPage = (): ReactElement => (
    <>
        <Layout>
            <GroupForm />
        </Layout>
    </>
);

export default CreateGroupPage;
