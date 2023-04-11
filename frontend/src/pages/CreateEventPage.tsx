import type { ReactElement } from "react";
import EventForm from "../components/EventForm";
import Layout from "./Layout";

const CreateEventPage = (): ReactElement => (
    <>
        <Layout>
            <EventForm />
        </Layout>
    </>
);

export default CreateEventPage;
