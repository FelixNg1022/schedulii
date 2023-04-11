import type { ReactElement } from "react";
import React from "react";
import "../App.css";
import Navbar from "../components/Navbar";

export type LayoutProps = {
    children?: React.ReactNode;
};

const Layout = ({ children }: LayoutProps): ReactElement => (
    <>
        <Navbar />
        <div className="content">{children}</div>
    </>
);

export default Layout;
