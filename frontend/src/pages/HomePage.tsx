import type { ReactElement } from "react";
import "../pages/HomePage.css";
import Layout from "./Layout";

const HomePage = (): ReactElement => (
    <Layout>
        <section className="container">
            <div>
                <h1>Your Calendar</h1>
                <p>The calendar component can go here.</p>
            </div>
            <div>
                <h1>Your Groups</h1>
            </div>
        </section>
    </Layout>
);

export default HomePage;
